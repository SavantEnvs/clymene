package logql

import (
	"github.com/Clymene-project/Clymene/cmd/promtail/app/logentry/logql"
)

// Fuzz feeds the same text to the LogQL expression parser and the matcher parser.
func Fuzz(data []byte) int {
	s := string(data)
	_, _ = logql.ParseExpr(s)
	_, _ = logql.ParseMatchers(s)
	return 0
}
