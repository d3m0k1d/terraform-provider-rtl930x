package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPTimers describes the exact three-value RIP basic timer form.
type RIPTimers struct {
	Update  int
	Timeout int
	Garbage int
}

// Validate checks the firmware-supported range for each basic RIP timer.
func (t RIPTimers) Validate() error {
	for _, value := range []int{t.Update, t.Timeout, t.Garbage} {
		if value < 5 || int64(value) > 2147483647 {
			return fmt.Errorf("RIP basic timer values must be between 5 and 2147483647 seconds")
		}
	}
	return nil
}

// Command returns the exact RIP basic timer command.
func (t RIPTimers) Command() string {
	return fmt.Sprintf("timers basic %d %d %d", t.Update, t.Timeout, t.Garbage)
}

// RIPTimersState reports the explicit RIP basic timer setting.
func (s *Switch) RIPTimersState() (processExists bool, setting RIPTimers, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, RIPTimers{}, false, err
	}
	setting, configured, err = parseRIPTimers(lines)
	return processExists, setting, configured, err
}

func parseRIPTimers(lines []string) (RIPTimers, bool, error) {
	var setting RIPTimers
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "timers" {
			continue
		}
		if configured || len(fields) != 5 || fields[1] != "basic" {
			return RIPTimers{}, false, fmt.Errorf("unsupported or duplicate RIP timer setting")
		}
		values := []*int{&setting.Update, &setting.Timeout, &setting.Garbage}
		for i, target := range values {
			value, parseErr := strconv.Atoi(fields[i+2])
			if parseErr != nil {
				return RIPTimers{}, false, fmt.Errorf("invalid RIP basic timer setting")
			}
			*target = value
		}
		if err := setting.Validate(); err != nil {
			return RIPTimers{}, false, err
		}
		configured = true
	}
	return setting, configured, nil
}

// SetRIPTimers creates or removes one exact RIP basic timer setting.
func (s *Switch) SetRIPTimers(setting RIPTimers, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return setRIPProcessSetting(
		setting, present, setting.Command(), "no timers basic", s.RIPTimersState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP basic timers are already configured",
			managedValueDiff:  "RIP basic timers changed from the managed values",
			configurePresent:  "configure RIP basic timers",
			configureAbsent:   "configure RIP basic timers",
			verify:            "verify RIP basic timers",
			differs:           "RIP basic timers differ after configuration",
		},
	)
}
