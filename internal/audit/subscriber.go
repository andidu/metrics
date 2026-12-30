// package "audit" contains logic for subscribers on MetricsReceived event.
package audit

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/andidu/metrics/internal/models"
	"github.com/andidu/metrics/internal/utils"
)

type MetricSubscriber interface {
	OnMetricsReceived(event models.AuditEvent)
}

func NewFileWriterSubscriber(filepath string) MetricSubscriber {
	return fileWriterSubscriber{
		filepath: filepath,
	}
}

func NewPostSenderSubscriber(url string) MetricSubscriber {
	return postSenderSubscriber{
		url: url,
	}
}

type fileWriterSubscriber struct {
	filepath string
}

func (s fileWriterSubscriber) OnMetricsReceived(event models.AuditEvent) {
	file, err := os.OpenFile(s.filepath, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		utils.Logger.Errorln(err)
		return
	}
	defer file.Close()

	if err := json.NewEncoder(file).Encode(event); err != nil {
		utils.Logger.Errorln(err)
	}
}

type postSenderSubscriber struct {
	url string
}

func (s postSenderSubscriber) OnMetricsReceived(event models.AuditEvent) {
	var data, err = json.Marshal(event)
	if err != nil {
		utils.Logger.Errorln(err)
		return
	}

	client := http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Post(s.url, "application/json", bytes.NewReader(data))
	if err != nil {
		utils.Logger.Errorln(err)
		return
	}
	resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		utils.Logger.Errorln("Non 2XX status code: ", resp.StatusCode)
	}
}
