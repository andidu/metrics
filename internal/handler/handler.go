package handler

import (
	"time"

	"github.com/andidu/metrics/internal/audit"
	"github.com/andidu/metrics/internal/models"
	"github.com/andidu/metrics/internal/service"
)

// Hander for the metrics server. Handles http requests and passes them to the `service`.
// Keeps track of existing subscribers. To update subscriber list use `AddSubscribers`.
type Handler struct {
	service     service.Service
	subscribers []audit.MetricSubscriber
}

func New(s service.MemStorage) Handler {
	return Handler{
		service: service.NewService(s),
	}
}

func (h *Handler) AddSubscribers(metricSubscribers []audit.MetricSubscriber) {
	h.subscribers = metricSubscribers
}

func (h Handler) notifyAll(metrics []models.Metrics, ip string) {
	if len(h.subscribers) == 0 {
		return
	}

	var names = make([]string, len(metrics))
	for i, name := range metrics {
		names[i] = name.ID
	}

	h.notifyAllNames(names, ip)
}

func (h Handler) notifyAllNames(metricNames []string, ip string) {
	if len(h.subscribers) == 0 {
		return
	}

	var event = models.AuditEvent{
		TS:        time.Now().Unix(),
		Metrics:   metricNames,
		IPAddress: ip,
	}
	for _, s := range h.subscribers {
		s.OnMetricsReceived(event)
	}
}
