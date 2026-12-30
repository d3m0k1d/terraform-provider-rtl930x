package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RADIUSServerDeadTime describes the only dead-server interval with lifecycle evidence.
type RADIUSServerDeadTime struct {
	Minutes int
}

// Validate limits management to the exact dead-time value verified on firmware.
func (s RADIUSServerDeadTime) Validate() error {
	if s.Minutes != 1 {
		return fmt.Errorf("only the lifecycle-verified RADIUS dead-time of 1 minute is supported")
	}
	return nil
}

// Command returns the exact global RADIUS dead-time command.
func (s RADIUSServerDeadTime) Command() string {
	return "radius-server dead-time " + strconv.Itoa(s.Minutes)
}

// RADIUSServerDeadTimeState reports whether the supported global dead-time is configured.
func (s *Switch) RADIUSServerDeadTimeState() (bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRADIUSServerDeadTime(config)
}

func parseRADIUSServerDeadTime(config string) (bool, error) {
	configured := false
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimLeft(line, " \t") != line {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 || !strings.EqualFold(fields[0], "radius-server") || !strings.EqualFold(fields[1], "dead-time") {
			continue
		}
		if len(fields) != 3 || fields[2] != "1" || configured {
			return false, fmt.Errorf("unsupported or duplicate RADIUS server dead-time setting")
		}
		configured = true
	}
	return configured, nil
}

// SetRADIUSServerDeadTime creates or removes the exact lifecycle-verified setting.
func (s *Switch) SetRADIUSServerDeadTime(setting RADIUSServerDeadTime, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	configured, err := s.RADIUSServerDeadTimeState()
	if err != nil {
		return err
	}
	if configured == present {
		return fmt.Errorf("RADIUS server dead-time state already matches requested presence")
	}
	command := setting.Command()
	if !present {
		command = "no radius-server dead-time"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure RADIUS server dead-time: %w", err)
	}
	actual, err := s.RADIUSServerDeadTimeState()
	if err != nil {
		return fmt.Errorf("verify RADIUS server dead-time: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RADIUS server dead-time differs after configuration")
	}
	return nil
}
