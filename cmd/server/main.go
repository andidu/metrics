package main

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/andidu/metrics/internal/audit"
	config "github.com/andidu/metrics/internal/config/server"
	"github.com/andidu/metrics/internal/gzip"
	"github.com/andidu/metrics/internal/handler"
	"github.com/andidu/metrics/internal/hash"
	"github.com/andidu/metrics/internal/mfiles"
	"github.com/andidu/metrics/internal/repository"
	"github.com/andidu/metrics/internal/router"
	"github.com/andidu/metrics/internal/service"
	"github.com/andidu/metrics/internal/storage"
	"github.com/andidu/metrics/internal/utils"

	_ "net/http/pprof"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	utils.InitLogger()
	defer utils.Logger.Sync()

	go func() {
		if err := http.ListenAndServe("127.0.0.1:6060", nil); err != nil {
			utils.Logger.Errorln(err)
		}
	}()

	var flags, err = config.ParseConfig()
	if err != nil {
		utils.Logger.Errorln(err)
		return
	}

	var db *sql.DB
	if flags.DB.Dsn == "" {
		db = nil
	} else {
		st, err := storage.NewDBStorage(flags.DB.Dsn)
		if err != nil {
			utils.Logger.Errorln(err)
			return
		}
		defer st.Close()

		db = st.DB
	}
	var storage = restoreMemStorageOrCreateNew(flags.Store, db)
	if storage == nil {
		return
	}

	var metricSubscribers []audit.MetricSubscriber
	if flags.Audit.File != "" {
		metricSubscribers = append(metricSubscribers, audit.NewFileWriterSubscriber(flags.Audit.File))
	}
	if flags.Audit.URL != "" {
		metricSubscribers = append(metricSubscribers, audit.NewPostSenderSubscriber(flags.Audit.URL))
	}

	var h handler.Handler
	if flags.Store.StoreInterval != 0 {
		startPeriodicMemStorageBumps(storage, flags.Store.StoreInterval, flags.Store.FileStoragePath)
		h = handler.New(storage)
	} else {
		h = handler.New(
			mfiles.SavingStorage{
				MemStorage: storage,
				Filename:   flags.Store.FileStoragePath,
			},
		)
	}
	h.AddSubscribers(metricSubscribers)

	r := router.MetricsRouter(h)

	err = http.ListenAndServe(flags.ServerAddress, gzip.WithGzip(hash.WithHash(utils.WithLogging(r), flags.HashKey)))
	if err != nil {
		println("Server didn't start", err.Error())
	}
}

// returns MemStorage or nil on error
func restoreMemStorageOrCreateNew(storeFlags config.Store, db *sql.DB) service.MemStorage {
	if storeFlags.Restore {
		storage, err := mfiles.Restore(storeFlags.FileStoragePath, db)
		if err != nil {
			utils.Logger.Errorln("Unable to restore storage state", err)
			return nil
		} else {
			return storage
		}
	} else {
		return repository.NewMemStorage(db)
	}
}

func startPeriodicMemStorageBumps(m service.MemStorage, interval uint, filename string) {
	go func() {
		for {
			time.Sleep(time.Duration(interval) * time.Second)

			err := mfiles.Save(filename, m)
			if err != nil {
				utils.Logger.Errorln("unable to save mem storage", err)
			}
		}
	}()
}
