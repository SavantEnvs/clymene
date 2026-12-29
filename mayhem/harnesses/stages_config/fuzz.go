package stages_config

import (
	"github.com/Clymene-project/Clymene/cmd/promtail/app/logentry/stages"
	"github.com/prometheus/client_golang/prometheus"
	"go.uber.org/zap"
	"gopkg.in/yaml.v2"
)

// Fuzz builds a promtail pipeline from a YAML list of stage configs, as a scrape config does.
func Fuzz(data []byte) int {
	var cfg stages.PipelineStages
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return -1
	}
	if _, err := stages.NewPipeline(zap.NewNop(), cfg, nil, prometheus.NewRegistry()); err != nil {
		return -1
	}
	return 0
}
