package checks

import (
	"regexp"
	"strconv"
	"strings"
)

var promRE = regexp.MustCompile(`^([a-zA-Z_:][a-zA-Z0-9_:]*)(?:\{[^}]*\})?\s+([+-]?(?:\d+(?:\.\d*)?|\.\d+)(?:[eE][+-]?\d+)?)$`)

func ParsePrometheus(text string) map[string]float64 {
	metrics := map[string]float64{}
	for _, raw := range strings.Split(text, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		match := promRE.FindStringSubmatch(line)
		if len(match) != 3 {
			continue
		}
		if _, exists := metrics[match[1]]; exists {
			continue
		}
		value, err := strconv.ParseFloat(match[2], 64)
		if err == nil {
			metrics[match[1]] = value
		}
	}
	return metrics
}
