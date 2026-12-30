package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/andidu/metrics/internal/service"
	"github.com/andidu/metrics/internal/utils"
)

func (h Handler) HandleUpdateTypeNameValue(writer http.ResponseWriter, request *http.Request) {
	if request.Method != http.MethodPost {
		writer.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	t := chi.URLParam(request, "type")
	name := chi.URLParam(request, "name")
	strvalue := chi.URLParam(request, "value")

	err := h.service.UpdateMetric(t, name, strvalue)
	if err == nil {
		h.notifyAllNames([]string{name}, utils.GetIP(request))
	}
	createUpdateResponse(err, writer)
}

// checks the error from Service.UpdateMetric and returns the correct result for the user
func createUpdateResponse(err error, writer http.ResponseWriter) {
	switch err {
	case service.ErrUnknownMetricType:
		writer.WriteHeader(http.StatusBadRequest)
		return
	case service.ErrWrongMetricValue:
		writer.WriteHeader(http.StatusBadRequest)
		return
	case service.ErrInternalStorage:
		writer.WriteHeader(http.StatusInternalServerError)
		writer.Write([]byte(http.StatusText(http.StatusInternalServerError)))
		return
	}

	writer.WriteHeader(http.StatusOK)
}
