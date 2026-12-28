package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPMaximumPrefix describes the tested maximum-prefix command including warning percentage.
type RIPMaximumPrefix struct {
	Maximum        int
	WarningPercent int
}

// Validate checks the firmware-supported maximum-prefix and warning ranges.
func (m RIPMaximumPrefix) Validate() error {
	if m.Maximum < 1 || m.Maximum > 65535 {
		return fmt.Errorf("RIP maximum-prefix must be between 1 and 65535")
	}
	if m.WarningPercent != 0 && (m.WarningPercent < 1 || m.WarningPercent > 100) {
		return fmt.Errorf("RIP maximum-prefix warning percentage must be between 1 and 100")
	}
	return nil
}

// Command returns the exact RIP maximum-prefix command with warning percentage.
func (m RIPMaximumPrefix) Command() string {
	if m.WarningPercent == 0 {
		return fmt.Sprintf("maximum-prefix %d", m.Maximum)
	}
	return fmt.Sprintf("maximum-prefix %d %d", m.Maximum, m.WarningPercent)
}

// RIPMaximumPrefixState reports the tested explicit maximum-prefix form.
func (s *Switch) RIPMaximumPrefixState() (processExists bool, setting RIPMaximumPrefix, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, RIPMaximumPrefix{}, false, err
	}
	setting, configured, err = parseRIPMaximumPrefix(lines)
	return processExists, setting, configured, err
}

func parseRIPMaximumPrefix(lines []string) (RIPMaximumPrefix, bool, error) {
	var setting RIPMaximumPrefix
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "maximum-prefix" {
			continue
		}
		if configured || (len(fields) != 2 && len(fields) != 3) {
			return RIPMaximumPrefix{}, false, fmt.Errorf("unsupported or duplicate RIP maximum-prefix setting")
		}
		maximum, maxErr := strconv.Atoi(fields[1])
		warning := 0
		var warningErr error
		if len(fields) == 3 {
			warning, warningErr = strconv.Atoi(fields[2])
		}
		if maxErr != nil || warningErr != nil {
			return RIPMaximumPrefix{}, false, fmt.Errorf("invalid RIP maximum-prefix setting")
		}
		setting = RIPMaximumPrefix{Maximum: maximum, WarningPercent: warning}
		if err := setting.Validate(); err != nil {
			return RIPMaximumPrefix{}, false, err
		}
		configured = true
	}
	return setting, configured, nil
}

// SetRIPMaximumPrefix creates or removes the exact tested maximum-prefix form.
func (s *Switch) SetRIPMaximumPrefix(setting RIPMaximumPrefix, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return setRIPProcessSetting(
		setting, present, setting.Command(), "no maximum-prefix", s.RIPMaximumPrefixState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP maximum-prefix is already configured",
			managedValueDiff:  "RIP maximum-prefix changed from the managed values",
			configurePresent:  "configure RIP maximum-prefix",
			configureAbsent:   "configure RIP maximum-prefix",
			verify:            "verify RIP maximum-prefix",
			differs:           "RIP maximum-prefix differs after configuration",
		},
	)
}
