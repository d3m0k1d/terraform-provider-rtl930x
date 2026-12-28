package client

import (
	"fmt"
)

func (s *Switch) setRIPProcessStatement(kind, command string, present bool, state func() (bool, bool, error)) error {
	processExists, configured, err := state()
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist")
	}
	if configured == present {
		if present {
			return fmt.Errorf("%s is already configured", kind)
		}
		return nil
	}
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("configure %s: %w", kind, err)
	}
	actualProcess, actual, err := state()
	if err != nil {
		return fmt.Errorf("verify %s: %w", kind, err)
	}
	if !actualProcess || actual != present {
		return fmt.Errorf("%s differs after configuration", kind)
	}
	return nil
}
