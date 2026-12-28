package client

import (
	"fmt"
	"strings"
)

// RIPInterfaceVersion describes one explicit send/receive version setting on Vlan1.
type RIPInterfaceVersion struct {
	Interface string
	Direction string
	Version   string
}

// Validate checks the firmware-tested per-interface version forms.
func (v RIPInterfaceVersion) Validate() error {
	if v.Interface != "Vlan1" {
		return fmt.Errorf("only RIP interface Vlan1 is supported")
	}
	if v.Direction != "send" && v.Direction != "receive" {
		return fmt.Errorf("RIP interface version direction must be send or receive")
	}
	switch v.Direction {
	case "send":
		if v.Version != "1" && v.Version != "1-compatible" && v.Version != "2" {
			return fmt.Errorf("unsupported RIP send version")
		}
	case "receive":
		if v.Version != "1" && v.Version != "2" {
			return fmt.Errorf("unsupported RIP receive version")
		}
	}
	return nil
}

// Command returns the exact tested RIP interface version command.
func (v RIPInterfaceVersion) Command() string {
	return fmt.Sprintf("ip rip %s version %s", v.Direction, v.Version)
}

func (v RIPInterfaceVersion) inverse() string {
	return fmt.Sprintf("no ip rip %s version", v.Direction)
}

// RIPInterfaceVersionState reports whether the selected version is explicitly configured.
func (s *Switch) RIPInterfaceVersionState(setting RIPInterfaceVersion) (bool, error) {
	if err := setting.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRIPInterfaceVersion(config, setting)
}

func parseRIPInterfaceVersion(config string, setting RIPInterfaceVersion) (bool, error) {
	inVLAN1 := false
	configured := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "interface ") {
			name := strings.ReplaceAll(strings.TrimSpace(strings.TrimPrefix(lower, "interface ")), " ", "")
			inVLAN1 = name == "vlan1"
			continue
		}
		if !inVLAN1 {
			continue
		}
		if trimmed == "!" || lower == "end" {
			inVLAN1 = false
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) < 4 || fields[0] != "ip" || fields[1] != "rip" || fields[2] != setting.Direction || fields[3] != "version" {
			continue
		}
		if configured || len(fields) != 5 || fields[4] != setting.Version {
			return false, fmt.Errorf("Vlan1 RIP %s version differs from the supported setting", setting.Direction)
		}
		configured = true
	}
	return configured, nil
}

// SetRIPInterfaceVersion creates or removes the exact tested Vlan1 version setting.
func (s *Switch) SetRIPInterfaceVersion(setting RIPInterfaceVersion, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	configured, err := s.RIPInterfaceVersionState(setting)
	if err != nil {
		return err
	}
	if configured == present {
		if present {
			return fmt.Errorf("RIP interface version is already configured")
		}
		return nil
	}
	command := setting.Command()
	if !present {
		command = setting.inverse()
	}
	if err := s.client.Configure("config", "interface vlan 1", command, "end"); err != nil {
		return fmt.Errorf("configure RIP interface version: %w", err)
	}
	actual, err := s.RIPInterfaceVersionState(setting)
	if err != nil {
		return fmt.Errorf("verify RIP interface version: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RIP interface version differs after configuration")
	}
	return nil
}
