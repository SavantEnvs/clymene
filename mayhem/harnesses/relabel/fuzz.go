package relabel

import (
	"github.com/Clymene-project/Clymene/model/labels"
	"github.com/Clymene-project/Clymene/model/relabel"
	"gopkg.in/yaml.v2"
)

// Fuzz loads a list of relabel rules from YAML (the form a scrape config's relabel_configs takes) and
// applies them to a label set.
func Fuzz(data []byte) int {
	var cfgs []*relabel.Config
	if err := yaml.Unmarshal(data, &cfgs); err != nil {
		return -1
	}
	// A scrape config's relabel_configs never holds a nil rule (yaml `- null` is the only way to get one);
	// reject it rather than hand Process a nil *Config, which no real caller does.
	for _, c := range cfgs {
		if c == nil {
			return -1
		}
	}
	lset := labels.FromStrings(
		"__address__", "localhost:9090",
		"job", "node",
		"instance", "host-1",
		"__meta_kubernetes_pod_name", "pod-a",
		"foo", "bar",
	)
	relabel.Process(lset, cfgs...)
	return 0
}
