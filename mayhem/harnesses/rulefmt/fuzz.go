package rulefmt

import (
	"github.com/Clymene-project/Clymene/model/rulefmt"
)

// Fuzz parses and validates an alerting/recording rule file.
func Fuzz(data []byte) int {
	_, errs := rulefmt.Parse(data)
	if len(errs) > 0 {
		return -1
	}
	return 0
}
