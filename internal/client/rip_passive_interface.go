package client

import (
	"fmt"
)

// RIPPassiveInterface describes the one firmware-tested passive interface.
type RIPPassiveInterface struct {
	Interface string
}

// Validate checks the only passive interface with exact lifecycle evidence.
func (p RIPPassiveInterface) Validate() error {
	if p.Interface != "Vlan1" {
		return fmt.Errorf("only RIP passive interface Vlan1 is supported")
	}
	return nil
}

// Command returns the exact RIP passive-interface command.
func (p RIPPassiveInterface) Command() string {
	return "passive-interface vlan 1"
}

// RIPPassiveInterfaceState reports whether the tested interface is passive.
func (s *Switch) RIPPassiveInterfaceState(iface string) (processExists bool, configured bool, err error) {
	passive := RIPPassiveInterface{Interface: iface}
	if err := passive.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPPassiveInterface(lines, passive.Interface)
	return processExists, configured, err
}

func parseRIPPassiveInterface(lines []string, iface string) (bool, error) {
	wanted := "passive-interface " + iface
	configured := false
	for _, line := range lines {
		if line != wanted {
			continue
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP passive-interface statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPPassiveInterface creates or removes the exact tested passive-interface statement.
func (s *Switch) SetRIPPassiveInterface(passive RIPPassiveInterface, present bool) error {
	if err := passive.Validate(); err != nil {
		return err
	}
	return s.setRIPProcessStatement("RIP passive-interface", passive.Command(), present, func() (bool, bool, error) {
		processExists, configured, err := s.RIPPassiveInterfaceState(passive.Interface)
		return processExists, configured, err
	})
}
