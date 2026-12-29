package promtail_config

import (
	"github.com/Clymene-project/Clymene/cmd/promtail/app/config"
	"gopkg.in/yaml.v2"
)

// Fuzz loads a promtail config file (scrape configs, relabel and discovery configs).
func Fuzz(data []byte) int {
	var c config.Config
	if err := yaml.UnmarshalStrict(data, &c); err != nil {
		return -1
	}
	return 0
}
