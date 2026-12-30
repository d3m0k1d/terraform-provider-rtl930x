package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RADIUSServerRetransmit describes the only retransmit count with lifecycle evidence.
type RADIUSServerRetransmit struct {
	Count int
}

// Validate limits management to the exact retransmit count verified on firmware.
func (s RADIUSServerRetransmit) Validate() error {
	if s.Count != 2 {
		return fmt.Errorf("only the lifecycle-verified RADIUS retransmit count of 2 is supported")
	}
	return nil
}

// Command returns the exact global RADIUS retransmit command.
func (s RADIUSServerRetransmit) Command() string {
	return "radius-server retransmit " + strconv.Itoa(s.Count)
}

// RADIUSServerRetransmitState reports whether the supported global count is configured.
func (s *Switch) RADIUSServerRetransmitState() (bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRADIUSServerRetransmit(config)
}

func parseRADIUSServerRetransmit(config string) (bool, error) {
	configured := false
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimLeft(line, " \t") != line {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) == 0 || !strings.EqualFold(fields[0], "radius-server") {
			continue
		}
		if len(fields) < 2 || !strings.EqualFold(fields[1], "retransmit") {
			continue
		}
		if len(fields) != 3 || fields[2] != "2" || configured {
			return false, fmt.Errorf("unsupported or duplicate RADIUS server retransmit setting")
		}
		configured = true
	}
	return configured, nil
}

// SetRADIUSServerRetransmit creates or removes the exact lifecycle-verified setting.
func (s *Switch) SetRADIUSServerRetransmit(setting RADIUSServerRetransmit, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	configured, err := s.RADIUSServerRetransmitState()
	if err != nil {
		return err
	}
	if configured == present {
		return fmt.Errorf("RADIUS server retransmit state already matches requested presence")
	}
	command := setting.Command()
	if !present {
		command = "no radius-server retransmit"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure RADIUS server retransmit: %w", err)
	}
	actual, err := s.RADIUSServerRetransmitState()
	if err != nil {
		return fmt.Errorf("verify RADIUS server retransmit: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RADIUS server retransmit differs after configuration")
	}
	return nil
}
