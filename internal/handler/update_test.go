package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/andidu/metrics/internal/handler"
	"github.com/andidu/metrics/internal/models"
	"github.com/andidu/metrics/internal/repository"
	"github.com/andidu/metrics/internal/router"
	"github.com/andidu/metrics/internal/testutils"
)

func TestHandler_HandleUpdate(t *testing.T) {
	memStorage := repository.NewMemStorage(nil)
	ts := httptest.NewServer(router.MetricsRouter(handler.New(memStorage)))
	defer ts.Close()

	var v9 = int64(9)
	var v901 = 9.01

	tests := []struct {
		m models.Metrics
	}{
		{
			m: models.Metrics{
				ID:    "test1",
				MType: models.Gauge,
				Value: &v901,
				Delta: nil,
			},
		},
		{
			m: models.Metrics{
				ID:    "test2",
				MType: models.Counter,
				Value: nil,
				Delta: &v9,
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.m.ID, func(t *testing.T) {
			body, err := json.Marshal(tt.m)
			require.NoError(t, err)

			var initialValue = int64(0)
			if tt.m.MType == models.Counter {
				counters, err := memStorage.Counters()
				assert.NoError(t, err)

				initialValue = counters[tt.m.ID]
			}

			resp, _ := testutils.TestRequestWithBody(t, ts, http.MethodPost, "/update/", bytes.NewReader(body))
			assert.Equal(t, 200, resp.StatusCode)
			if tt.m.MType == models.Gauge {
				gauges, err := memStorage.Gauges()
				assert.NoError(t, err)

				assert.Equal(t, *tt.m.Value, gauges[tt.m.ID])
			} else {
				counters, err := memStorage.Counters()
				assert.NoError(t, err)

				assert.Equal(t, (*(tt.m.Delta))+initialValue, counters[tt.m.ID])
			}
			resp.Body.Close()
		})
	}
}
