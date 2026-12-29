package promtail_gateway_http

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"

	"github.com/Clymene-project/Clymene/cmd/promtail-gateway/app/handler"
	"github.com/Clymene-project/Clymene/storage/logstore"
	"go.uber.org/zap"
)

type nopWriter struct{}

func (nopWriter) Writelog(context.Context, string, logstore.Batch) (int, int64, int64, error) {
	return 0, 0, 0, nil
}

var h = handler.NewHTTPHandler(zap.NewNop(), nopWriter{})

// Fuzz POSTs the input as the JSON body of a log push (a ProducerBatch) to the promtail-gateway's
// RequestLogs handler, as the HTTP server would call it. The handler holds no per-request state.
func Fuzz(data []byte) int {
	req := httptest.NewRequest(http.MethodPost, "/api/logs", bytes.NewReader(data))
	rec := httptest.NewRecorder()
	h.RequestLogs(rec, req)
	if rec.Code != http.StatusNoContent {
		return -1
	}
	return 0
}
