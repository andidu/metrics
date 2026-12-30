package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andidu/metrics/internal/service"
)

func (h Handler) HandleGet(writer http.ResponseWriter, request *http.Request) {
	t := chi.URLParam(request, "type")
	name := chi.URLParam(request, "name")

	if t != "gauge" && t != "counter" {
		writer.WriteHeader(http.StatusBadRequest)
		return
	}

	if t == "gauge" {
		handleGetGauge(h, writer, name)
	} else {
		handleGetCounter(h, writer, name)
	}
}

func handleGetCounter(h Handler, writer http.ResponseWriter, name string) {
	val, err := h.service.GetCounter(name)
	if err != nil {
		if errors.Is(err, service.ErrNoElement) {
			writer.WriteHeader(http.StatusNotFound)
		} else {
			writer.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	writer.Write([]byte(val))
}

func handleGetGauge(h Handler, writer http.ResponseWriter, name string) {
	val, err := h.service.GetGauge(name)
	if err != nil {
		if errors.Is(err, service.ErrNoElement) {
			writer.WriteHeader(http.StatusNotFound)
		} else {
			writer.WriteHeader(http.StatusInternalServerError)
		}
		return
	}

	writer.Write([]byte(val))
}
