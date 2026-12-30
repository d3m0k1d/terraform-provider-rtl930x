package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RADIUSServerTimeout describes the only timeout value with lifecycle evidence.
type RADIUSServerTimeout struct {
	Seconds int
}

// Validate limits management to the exact timeout value verified on firmware.
func (s RADIUSServerTimeout) Validate() error {
	if s.Seconds != 2 {
		return fmt.Errorf("only the lifecycle-verified RADIUS timeout of 2 seconds is supported")
	}
	return nil
}

// Command returns the exact global RADIUS timeout command.
func (s RADIUSServerTimeout) Command() string {
	return "radius-server timeout " + strconv.Itoa(s.Seconds)
}

// RADIUSServerTimeoutState reports the exact supported global timeout.
func (s *Switch) RADIUSServerTimeoutState() (bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRADIUSServerTimeout(config)
}

func parseRADIUSServerTimeout(config string) (bool, error) {
	configured := false
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimLeft(line, " \t") != line {
			continue
		}
		trimmed := strings.TrimSpace(line)
		fields := strings.Fields(trimmed)
		if len(fields) == 0 || !strings.EqualFold(fields[0], "radius-server") {
			continue
		}
		if len(fields) < 2 || !strings.EqualFold(fields[1], "timeout") {
			continue
		}
		if len(fields) != 3 || fields[2] != "2" || configured {
			return false, fmt.Errorf("unsupported or duplicate RADIUS server timeout")
		}
		configured = true
	}
	return configured, nil
}

// SetRADIUSServerTimeout creates or removes the exact lifecycle-verified setting.
func (s *Switch) SetRADIUSServerTimeout(setting RADIUSServerTimeout, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	configured, err := s.RADIUSServerTimeoutState()
	if err != nil {
		return err
	}
	if configured == present {
		return fmt.Errorf("RADIUS server timeout state already matches requested presence")
	}
	command := setting.Command()
	if !present {
		command = "no radius-server timeout"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure RADIUS server timeout: %w", err)
	}
	actual, err := s.RADIUSServerTimeoutState()
	if err != nil {
		return fmt.Errorf("verify RADIUS server timeout: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RADIUS server timeout differs after configuration")
	}
	return nil
}
