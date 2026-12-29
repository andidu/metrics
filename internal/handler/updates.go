package handler

import (
	"bytes"
	"encoding/json"
	"net/http"

	models "github.com/andidu/metrics/internal/model"
	"github.com/andidu/metrics/internal/utils"
)

func (h Handler) HandleUpdates(writer http.ResponseWriter, request *http.Request) {
	var metrics = make([]models.Metrics, 0)
	buf := bufferPool.Get().(*bytes.Buffer)
	buf.Reset()
	defer bufferPool.Put(buf)

	_, err := buf.ReadFrom(request.Body)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	err = json.Unmarshal(buf.Bytes(), &metrics)
	if err != nil {
		http.Error(writer, err.Error(), http.StatusBadRequest)
		return
	}

	err = h.service.UpdateMetricsBatch(metrics)
	if err == nil {
		h.notifyAll(metrics, utils.GetIP(request))
	}
	createUpdateResponse(err, writer)
}
