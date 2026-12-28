package client

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// RIPDistance describes one process-wide or source-prefix RIP administrative distance.
type RIPDistance struct {
	Value        int
	SourcePrefix string
}

// Validate checks the firmware-supported RIP distance range.
func (d RIPDistance) Validate() error {
	if d.Value < 1 || d.Value > 255 {
		return fmt.Errorf("RIP distance must be between 1 and 255")
	}
	if d.SourcePrefix != "" {
		prefix, err := netip.ParsePrefix(d.SourcePrefix)
		if err != nil || prefix.Addr().Is4In6() || prefix != prefix.Masked() {
			return fmt.Errorf("RIP distance source prefix must be a canonical IPv4 prefix")
		}
	}
	return nil
}

// Command returns the exact RIP distance command.
func (d RIPDistance) Command() string {
	if d.SourcePrefix != "" {
		return fmt.Sprintf("distance %d %s", d.Value, d.SourcePrefix)
	}
	return fmt.Sprintf("distance %d", d.Value)
}

// RIPDistanceState reports the explicit process-wide RIP distance setting.
func (s *Switch) RIPDistanceState() (processExists bool, setting RIPDistance, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, RIPDistance{}, false, err
	}
	setting, configured, err = parseRIPDistance(lines)
	return processExists, setting, configured, err
}

func parseRIPDistance(lines []string) (RIPDistance, bool, error) {
	var setting RIPDistance
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "distance" {
			continue
		}
		if configured || (len(fields) != 2 && len(fields) != 3) {
			return RIPDistance{}, false, fmt.Errorf("unsupported or duplicate RIP distance setting")
		}
		value, err := strconv.Atoi(fields[1])
		if err != nil {
			return RIPDistance{}, false, fmt.Errorf("invalid RIP distance setting")
		}
		setting = RIPDistance{Value: value}
		if len(fields) == 3 {
			setting.SourcePrefix = fields[2]
		}
		if err := setting.Validate(); err != nil {
			return RIPDistance{}, false, err
		}
		configured = true
	}
	return setting, configured, nil
}

// SetRIPDistance creates or removes one exact process-wide RIP distance setting.
func (s *Switch) SetRIPDistance(setting RIPDistance, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	inverse := "no distance"
	if setting.SourcePrefix != "" {
		inverse += " " + setting.SourcePrefix
	}
	return setRIPProcessSetting(
		setting, present, setting.Command(), inverse, s.RIPDistanceState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP distance is already configured",
			managedValueDiff:  "RIP distance changed from the managed value",
			configurePresent:  "configure RIP distance",
			configureAbsent:   "configure RIP distance",
			verify:            "verify RIP distance",
			differs:           "RIP distance differs after configuration",
		},
	)
}
