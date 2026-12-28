package client

import "fmt"

// SetRIPInterfaceOption creates or removes one exact tested Vlan1 option.
func (s *Switch) SetRIPInterfaceOption(option RIPInterfaceOption, present bool) error {
	if err := option.Validate(); err != nil {
		return err
	}
	configured, err := s.RIPInterfaceOptionState(option)
	if err != nil {
		return err
	}
	if configured == present {
		if present {
			return fmt.Errorf("RIP interface option is already configured")
		}
		return nil
	}
	command := option.Command()
	if !present {
		command = option.inverse()
	}
	if err := s.client.Configure("config", "interface vlan 1", command, "end"); err != nil {
		return ripInterfaceOptionConfigureError(option, err)
	}
	actual, err := s.RIPInterfaceOptionState(option)
	if err != nil {
		return fmt.Errorf("verify RIP interface option: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RIP interface option differs after configuration")
	}
	return nil
}

func ripInterfaceOptionConfigureError(option RIPInterfaceOption, err error) error {
	if option.Option == RIPInterfaceOptionAuthenticationString {
		return fmt.Errorf("configure RIP interface authentication string: command failed")
	}
	return fmt.Errorf("configure RIP interface option: %w", err)
}
