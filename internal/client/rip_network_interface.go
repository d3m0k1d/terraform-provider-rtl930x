package client

import "fmt"

// RIPNetworkInterfaceStatement describes the lifecycle-tested Vlan1 RIP
// network statement. Firmware reads it back with the canonical name `Vlan1`.
type RIPNetworkInterfaceStatement struct {
	Interface string
}

// Validate limits this statement to the exact interface form with lifecycle
// evidence.
func (n RIPNetworkInterfaceStatement) Validate() error {
	if n.Interface != "Vlan1" {
		return fmt.Errorf("only the lifecycle-tested Vlan1 RIP network interface is supported")
	}
	return nil
}

// Command returns the canonical firmware readback form.
func (n RIPNetworkInterfaceStatement) Command() string {
	return "network " + n.Interface
}

// RIPNetworkInterfaceState reports whether the exact interface statement is
// present in the global RIP process.
func (s *Switch) RIPNetworkInterfaceState(iface string) (bool, bool, error) {
	statement := RIPNetworkInterfaceStatement{Interface: iface}
	if err := statement.Validate(); err != nil {
		return false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, false, fmt.Errorf("read running configuration: %w", err)
	}
	processExists, configured, err := parseRIPNetworkConfig(config, statement.Command())
	return processExists, configured, err
}

// SetRIPNetworkInterface creates or removes the exact tested interface
// statement without taking over an existing statement.
func (s *Switch) SetRIPNetworkInterface(statement RIPNetworkInterfaceStatement, present bool) error {
	if err := statement.Validate(); err != nil {
		return err
	}
	processExists, configured, err := s.RIPNetworkInterfaceState(statement.Interface)
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist; create it before managing network statements")
	}
	if present && configured {
		return fmt.Errorf("RIP network interface statement %q already exists", statement.Interface)
	}
	if !present && !configured {
		return nil
	}

	command := statement.Command()
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("set RIP network interface statement: %w", err)
	}

	actualProcess, actualStatement, err := s.RIPNetworkInterfaceState(statement.Interface)
	if err != nil {
		return fmt.Errorf("verify RIP network interface statement: %w", err)
	}
	if !actualProcess || actualStatement != present {
		return fmt.Errorf("RIP network interface state differs after configuration")
	}
	return nil
}
