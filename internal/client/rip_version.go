package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPVersion describes the one explicit RIP version setting with observable readback.
type RIPVersion struct {
	Version int
}

// Validate checks the supported explicit RIP version setting.
func (v RIPVersion) Validate() error {
	if v.Version != 1 {
		return fmt.Errorf("only explicit RIP version 1 is supported")
	}
	return nil
}

// Command returns the exact explicit RIP version command.
func (v RIPVersion) Command() string {
	return fmt.Sprintf("version %d", v.Version)
}

// RIPVersionState reports whether an explicit, observable RIP version is configured.
func (s *Switch) RIPVersionState() (processExists bool, version int, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, 0, false, err
	}
	version, configured, err = parseRIPVersion(lines)
	return processExists, version, configured, err
}

func parseRIPVersion(lines []string) (version int, configured bool, err error) {
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "version" {
			continue
		}
		if configured || len(fields) != 2 {
			return 0, false, fmt.Errorf("invalid or duplicate RIP version line")
		}
		value, parseErr := strconv.Atoi(fields[1])
		if parseErr != nil || value != 1 {
			return 0, false, fmt.Errorf("invalid explicit RIP version")
		}
		version = value
		configured = true
	}
	return version, configured, nil
}

// SetRIPVersion creates or removes the explicit RIP version 1 setting.
func (s *Switch) SetRIPVersion(setting RIPVersion, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return setRIPProcessSetting(
		setting.Version, present, setting.Command(), "no version", s.RIPVersionState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP version is already explicitly configured",
			managedValueDiff:  "RIP version changed from the managed value",
			configurePresent:  "set RIP version",
			configureAbsent:   "remove RIP version",
			verify:            "verify RIP version",
			differs:           "RIP version differs after configuration",
		},
	)
}
