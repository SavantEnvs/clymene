package textparse

import (
	"github.com/Clymene-project/Clymene/model/exemplar"
	"github.com/Clymene-project/Clymene/model/labels"
	"github.com/Clymene-project/Clymene/model/textparse"
)

// Fuzz walks every entry of the Prometheus text and the OpenMetrics parsers.
// The first byte picks the exposition format; the rest is the payload.
func Fuzz(data []byte) int {
	if len(data) == 0 {
		return -1
	}
	ct := "text/plain; version=0.0.4"
	if data[0]&1 == 1 {
		ct = "application/openmetrics-text"
	}
	p := textparse.New(data[1:], ct)
	for i := 0; i < 100000; i++ {
		e, err := p.Next()
		if err != nil {
			break
		}
		switch e {
		case textparse.EntrySeries:
			p.Series()
			var l labels.Labels
			p.Metric(&l)
			var ex exemplar.Exemplar
			p.Exemplar(&ex)
		case textparse.EntryHelp:
			p.Help()
		case textparse.EntryType:
			p.Type()
		case textparse.EntryUnit:
			p.Unit()
		case textparse.EntryComment:
			p.Comment()
		}
	}
	return 0
}
