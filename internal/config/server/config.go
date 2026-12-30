package config

import (
	"errors"
	"flag"
	"os"
	"strconv"
)

type config struct {
	ServerAddress string
	HashKey       string
	Audit         Audit
	Store         Store
	DB            DBConfig
}

type Audit struct {
	File string
	URL  string
}

type Store struct {
	StoreInterval   uint
	FileStoragePath string
	Restore         bool
}

type DBConfig struct {
	Dsn string
}

var ErrUnableToParseEnvVariable = errors.New("unable to parse env variable")

func ParseConfig() (config, error) {
	var serverAddress = flag.String("a", "localhost:8080", "Server IP addres")
	var hashKey = flag.String("k", "", "Key to use to verify client requests and respond to them")
	var storeInterval = flag.Uint("i", 300, "Interval between metrics disk dumps")
	var fileStoragePath = flag.String("f", "metrics.txt", "File path to the metrics dump file")
	var restore = flag.Bool("r", false, "Whether to restore metrics state from fileStoragePath")
	var dbDsn = flag.String("d", "", "DB connection string")
	var auditFile = flag.String("audit-file", "", "File to save the audit logs to")
	var auditURL = flag.String("audit-url", "", "URL to send the audit logs to")

	flag.Parse()

	addressEnv, found := os.LookupEnv("ADDRESS")
	if found {
		serverAddress = &addressEnv
	}
	hashKeyEnv, found := os.LookupEnv("KEY")
	if found {
		hashKey = &hashKeyEnv
	}

	storeIntervalEnv, found := os.LookupEnv("STORE_INTERVAL")
	if found {
		uint64Value, err := strconv.ParseUint(storeIntervalEnv, 10, 64)
		if err != nil {
			return config{}, ErrUnableToParseEnvVariable
		} else {
			uintValue := uint(uint64Value)
			storeInterval = &uintValue
		}
	}
	fileStoragePathEnv, found := os.LookupEnv("FILE_STORAGE_PATH")
	if found {
		fileStoragePath = &fileStoragePathEnv
	}
	restoreEnv, found := os.LookupEnv("RESTORE")
	if found {
		boolValue, err := strconv.ParseBool(restoreEnv)
		if err != nil {
			return config{}, ErrUnableToParseEnvVariable
		} else {
			restore = &boolValue
		}
	}
	dbDsnEnv, found := os.LookupEnv("DATABASE_DSN")
	if found {
		dbDsn = &dbDsnEnv
	}

	auditFileEnv, found := os.LookupEnv("AUDIT_FILE")
	if found {
		auditFile = &auditFileEnv
	}
	auditURLEnv, found := os.LookupEnv("AUDIT_URL")
	if found {
		auditURL = &auditURLEnv
	}

	return config{
		ServerAddress: *serverAddress,
		HashKey:       *hashKey,
		Store: Store{
			StoreInterval:   *storeInterval,
			FileStoragePath: *fileStoragePath,
			Restore:         *restore,
		},
		DB: DBConfig{
			Dsn: *dbDsn,
		},
		Audit: Audit{
			File: *auditFile,
			URL:  *auditURL,
		},
	}, nil
}
