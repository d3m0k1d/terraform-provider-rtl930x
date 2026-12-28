package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPReceiveBufferSize describes the tested RIP UDP receive-buffer setting.
type RIPReceiveBufferSize struct {
	Bytes int
}

// Validate checks the receive-buffer range reported by firmware help.
func (s RIPReceiveBufferSize) Validate() error {
	if s.Bytes < 8192 || int64(s.Bytes) > 2147483647 {
		return fmt.Errorf("RIP receive-buffer size must be between 8192 and 2147483647 bytes")
	}
	return nil
}

// Command returns the exact RIP receive-buffer-size command.
func (s RIPReceiveBufferSize) Command() string {
	return fmt.Sprintf("recv-buffer-size %d", s.Bytes)
}

// RIPReceiveBufferSizeState reports the explicit RIP receive-buffer setting.
func (s *Switch) RIPReceiveBufferSizeState() (bool, RIPReceiveBufferSize, bool, error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, RIPReceiveBufferSize{}, false, err
	}
	setting, configured, err := parseRIPReceiveBufferSize(lines)
	return processExists, setting, configured, err
}

func parseRIPReceiveBufferSize(lines []string) (RIPReceiveBufferSize, bool, error) {
	var setting RIPReceiveBufferSize
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "recv-buffer-size" {
			continue
		}
		if configured || len(fields) != 2 {
			return RIPReceiveBufferSize{}, false, fmt.Errorf("unsupported or duplicate RIP receive-buffer-size setting")
		}
		value, parseErr := strconv.Atoi(fields[1])
		if parseErr != nil {
			return RIPReceiveBufferSize{}, false, fmt.Errorf("invalid RIP receive-buffer-size setting")
		}
		setting.Bytes = value
		if err := setting.Validate(); err != nil {
			return RIPReceiveBufferSize{}, false, err
		}
		configured = true
	}
	return setting, configured, nil
}

// SetRIPReceiveBufferSize creates or removes one exact receive-buffer setting.
func (s *Switch) SetRIPReceiveBufferSize(setting RIPReceiveBufferSize, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return setRIPProcessSetting(
		setting, present, setting.Command(), "no recv-buffer-size", s.RIPReceiveBufferSizeState,
		func(command string) error { return s.client.Configure("config", "router rip", command, "end") },
		ripProcessSettingMessages{
			alreadyConfigured: "RIP receive-buffer size is already configured",
			managedValueDiff:  "RIP receive-buffer size changed from the managed value",
			configurePresent:  "configure RIP receive-buffer size",
			configureAbsent:   "configure RIP receive-buffer size",
			verify:            "verify RIP receive-buffer size",
			differs:           "RIP receive-buffer size differs after configuration",
		},
	)
}
