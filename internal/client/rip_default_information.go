package client

import (
	"fmt"
	"strings"
)

// RIPDefaultInformationState reports whether RIP default origination is configured.
func (s *Switch) RIPDefaultInformationState() (processExists, configured bool, err error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPDefaultInformation(lines)
	return processExists, configured, err
}

func parseRIPDefaultInformation(lines []string) (bool, error) {
	configured := false
	for _, line := range lines {
		if line == "default-information originate" {
			if configured {
				return false, fmt.Errorf("duplicate RIP default-information setting")
			}
			configured = true
		} else if strings.HasPrefix(line, "default-information ") {
			return false, fmt.Errorf("unsupported RIP default-information setting")
		}
	}
	return configured, nil
}

// SetRIPDefaultInformation creates or removes the exact default-origination statement.
func (s *Switch) SetRIPDefaultInformation(present bool) error {
	processExists, configured, err := s.RIPDefaultInformationState()
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist")
	}
	if configured == present {
		return fmt.Errorf("RIP default-information state already matches requested presence")
	}
	command := "default-information originate"
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("configure RIP default-information: %w", err)
	}
	actualProcess, actual, err := s.RIPDefaultInformationState()
	if err != nil {
		return fmt.Errorf("verify RIP default-information: %w", err)
	}
	if !actualProcess || actual != present {
		return fmt.Errorf("RIP default-information differs after configuration")
	}
	return nil
}
