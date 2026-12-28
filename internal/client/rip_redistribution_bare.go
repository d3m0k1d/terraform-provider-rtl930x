package client

import (
	"fmt"
	"strings"
)

// RIPRedistributeConnectedState reports whether connected routes are redistributed by RIP.
func (s *Switch) RIPRedistributeConnectedState() (processExists bool, configured bool, err error) {
	return s.ripRedistributeSourceState("connected")
}

// SetRIPRedistributeConnected creates or removes the exact connected-route redistribution setting.
func (s *Switch) SetRIPRedistributeConnected(present bool) error {
	return s.setRIPBareRedistribution("connected", present)
}

// RIPRedistributeStaticState reports whether static routes are redistributed by RIP.
func (s *Switch) RIPRedistributeStaticState() (processExists bool, configured bool, err error) {
	return s.ripRedistributeSourceState("static")
}

func parseRIPBareRedistribution(lines []string, source string) (bool, error) {
	statement := "redistribute " + source
	configured := false
	for _, line := range lines {
		if strings.HasPrefix(line, statement+" ") {
			return false, fmt.Errorf("unsupported RIP %s redistribution options", source)
		}
		if line != statement {
			continue
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP %s redistribution statement", source)
		}
		configured = true
	}
	return configured, nil
}

func (s *Switch) ripRedistributeSourceState(source string) (bool, bool, error) {
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err := parseRIPBareRedistribution(lines, source)
	return processExists, configured, err
}

func (s *Switch) setRIPBareRedistribution(source string, present bool) error {
	processExists, configured, err := s.ripRedistributeSourceState(source)
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist")
	}
	if configured == present {
		if present {
			return fmt.Errorf("RIP %s redistribution is already configured", source)
		}
		return nil
	}
	command := "redistribute " + source
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("configure RIP %s redistribution: %w", source, err)
	}
	actualProcess, actual, err := s.ripRedistributeSourceState(source)
	if err != nil {
		return fmt.Errorf("verify RIP %s redistribution: %w", source, err)
	}
	if !actualProcess || actual != present {
		return fmt.Errorf("RIP %s redistribution differs after configuration", source)
	}
	return nil
}

// SetRIPRedistributeStatic creates or removes the exact static-route redistribution setting.
func (s *Switch) SetRIPRedistributeStatic(present bool) error {
	return s.setRIPBareRedistribution("static", present)
}
