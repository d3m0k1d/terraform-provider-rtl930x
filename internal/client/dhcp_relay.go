package client

import (
	"fmt"
	"strings"
)

// DHCPRelayInformation reports the device's DHCP relay option 82 settings.
type DHCPRelayInformation struct {
	ServerOptionEnabled bool
	RelayOptionEnabled  bool
}

// DHCPRelayInformation reads relay option 82 status without changing configuration.
func (s *Switch) DHCPRelayInformation() (DHCPRelayInformation, error) {
	output, err := s.Execute("show ip dhcp relay information option")
	if err != nil {
		return DHCPRelayInformation{}, fmt.Errorf("read DHCP relay information status: %w", err)
	}
	return parseDHCPRelayInformation(output)
}

// SetDHCPRelayOption82 changes only the relay-side Option 82 flag and verifies the result.
func (s *Switch) SetDHCPRelayOption82(enabled bool) error {
	if s == nil || s.client == nil {
		return fmt.Errorf("set DHCP relay option 82: client is not initialized")
	}
	current, err := s.DHCPRelayInformation()
	if err != nil {
		return err
	}
	if current.RelayOptionEnabled == enabled {
		return nil
	}
	command := "no ip dhcp relay information option"
	if enabled {
		command = "ip dhcp relay information option"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure DHCP relay option 82: %w", err)
	}
	actual, err := s.DHCPRelayInformation()
	if err != nil {
		return fmt.Errorf("verify DHCP relay option 82: %w", err)
	}
	if actual.RelayOptionEnabled != enabled || actual.ServerOptionEnabled != current.ServerOptionEnabled {
		return fmt.Errorf("DHCP relay option 82 status differs after configuration")
	}
	return nil
}

func parseDHCPRelayInformation(output string) (DHCPRelayInformation, error) {
	const (
		serverPrefix = "ip dhcp server relay information option(i.e. option 82) is "
		relayPrefix  = "ip dhcp relay information option(i.e. option 82) is "
	)
	var status DHCPRelayInformation
	serverFound, relayFound := false, false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, serverPrefix) {
			if serverFound {
				return DHCPRelayInformation{}, fmt.Errorf("duplicate DHCP server relay information status")
			}
			serverFound = true
			enabled, err := parseDHCPEnabled(strings.TrimPrefix(line, serverPrefix))
			if err != nil {
				return DHCPRelayInformation{}, fmt.Errorf("invalid DHCP server relay information status: %w", err)
			}
			status.ServerOptionEnabled = enabled
			continue
		}
		if strings.HasPrefix(line, relayPrefix) {
			if relayFound {
				return DHCPRelayInformation{}, fmt.Errorf("duplicate DHCP relay information status")
			}
			relayFound = true
			enabled, err := parseDHCPEnabled(strings.TrimPrefix(line, relayPrefix))
			if err != nil {
				return DHCPRelayInformation{}, fmt.Errorf("invalid DHCP relay information status: %w", err)
			}
			status.RelayOptionEnabled = enabled
		}
	}
	if !serverFound || !relayFound {
		return DHCPRelayInformation{}, fmt.Errorf("incomplete DHCP relay information status")
	}
	return status, nil
}

func parseDHCPEnabled(value string) (bool, error) {
	switch value {
	case "enabled":
		return true, nil
	case "disabled":
		return false, nil
	default:
		return false, fmt.Errorf("unexpected status %q", value)
	}
}
