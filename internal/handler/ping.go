package handler

import (
	"net/http"
)

func (h Handler) HandlePing(writer http.ResponseWriter, request *http.Request) {
	isDBConnected := h.service.Ping()

	if isDBConnected {
		writer.WriteHeader(http.StatusOK)
	} else {
		writer.WriteHeader(http.StatusInternalServerError)
	}
}
