package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPDefaultMetric describes the configured metric for routes redistributed into RIP.
type RIPDefaultMetric struct {
	Metric int
}

// Validate checks the firmware-supported RIP metric range.
func (m RIPDefaultMetric) Validate() error {
	if m.Metric < 1 || m.Metric > 16 {
		return fmt.Errorf("RIP default metric must be between 1 and 16")
	}
	return nil
}

// Command returns the exact RIP default-metric command.
func (m RIPDefaultMetric) Command() string {
	return fmt.Sprintf("default-metric %d", m.Metric)
}

// RIPDefaultMetricState reports whether the process and an explicit default metric exist.
func (s *Switch) RIPDefaultMetricState() (processExists bool, metric int, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, 0, false, err
	}
	metric, configured, err = parseRIPDefaultMetric(lines)
	return processExists, metric, configured, err
}

func parseRIPDefaultMetric(lines []string) (metric int, configured bool, err error) {
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "default-metric" {
			continue
		}
		if configured || len(fields) != 2 {
			return 0, false, fmt.Errorf("invalid or duplicate RIP default-metric line")
		}
		value, parseErr := strconv.Atoi(fields[1])
		if parseErr != nil || value < 1 || value > 16 {
			return 0, false, fmt.Errorf("invalid RIP default-metric value")
		}
		metric = value
		configured = true
	}
	return metric, configured, nil
}

// SetRIPDefaultMetric creates or removes one exact RIP default-metric setting.
func (s *Switch) SetRIPDefaultMetric(setting RIPDefaultMetric, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return setRIPProcessSetting(
		setting.Metric, present, setting.Command(), "no default-metric", s.RIPDefaultMetricState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP default metric is already configured",
			managedValueDiff:  "RIP default metric changed from the managed value",
			configurePresent:  "set RIP default metric",
			configureAbsent:   "remove RIP default metric",
			verify:            "verify RIP default metric",
			differs:           "RIP default metric differs after configuration",
		},
	)
}
