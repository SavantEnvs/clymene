package gateway_http

import (
	"bytes"
	"net/http"
	"net/http/httptest"

	"github.com/Clymene-project/Clymene/cmd/gateway/app/handler"
	"github.com/Clymene-project/Clymene/prompb"
	"go.uber.org/zap"
)

type nopWriter struct{}

func (nopWriter) WriteMetric([]prompb.TimeSeries) error { return nil }

var h = handler.NewHTTPHandler(zap.NewNop(), nopWriter{})

// Fuzz POSTs the input as the body of a remote-write request (snappy + protobuf) to the gateway's
// RequestMetrics handler, as the HTTP server would call it. The handler holds no per-request state.
func Fuzz(data []byte) int {
	req := httptest.NewRequest(http.MethodPost, "/api/metrics", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.RequestMetrics(rec, req)
	if rec.Code != http.StatusNoContent {
		return -1
	}
	return 0
}
