package client

import (
	"fmt"
	"strings"
)

// RIPInterfaceOptionState reports whether one exact tested option is present on Vlan1.
func (s *Switch) RIPInterfaceOptionState(option RIPInterfaceOption) (bool, error) {
	if err := option.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRIPInterfaceOption(ripVLAN1InterfaceLines(config), option)
}

// RIPInterfaceAuthenticationStringState reads a configured Vlan1 authentication string.
// Callers must store and handle the returned value as sensitive data.
func (s *Switch) RIPInterfaceAuthenticationStringState() (string, bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRIPInterfaceAuthenticationString(ripVLAN1InterfaceLines(config))
}

func parseRIPInterfaceAuthenticationString(lines []string) (string, bool, error) {
	const prefix = "ip rip authentication string "
	var value string
	configured := false
	for _, line := range lines {
		if strings.HasPrefix(line, prefix) {
			candidate := strings.TrimPrefix(line, prefix)
			if !validRIPAuthenticationString(candidate) {
				return "", false, fmt.Errorf("unsupported Vlan1 RIP authentication string form")
			}
			if configured {
				return "", false, fmt.Errorf("duplicate Vlan1 RIP authentication string")
			}
			value = candidate
			configured = true
			continue
		}
		if strings.HasPrefix(line, "ip rip authentication") || strings.HasPrefix(line, "no ip rip authentication") {
			return "", false, fmt.Errorf("Vlan1 RIP authentication differs from supported form")
		}
	}
	return value, configured, nil
}

func parseRIPInterfaceOption(lines []string, option RIPInterfaceOption) (bool, error) {
	wanted := option.Command()
	found := false
	for _, line := range lines {
		if line == wanted {
			if found {
				return false, fmt.Errorf("duplicate Vlan1 RIP interface option")
			}
			found = true
			continue
		}
		if option.Option == RIPInterfaceOptionAggregateAddress &&
			(strings.HasPrefix(line, "ip rip aggregate-address ") || strings.HasPrefix(line, "no ip rip aggregate-address ")) {
			continue
		}
		if conflictsWithRIPInterfaceOption(line, option.Option) {
			return false, fmt.Errorf("Vlan1 RIP interface option differs from supported form")
		}
	}
	return found, nil
}

func conflictsWithRIPInterfaceOption(line, option string) bool {
	switch option {
	case RIPInterfaceOptionSendPacketDisabled:
		return strings.HasPrefix(line, "ip rip send-packet") || strings.HasPrefix(line, "no ip rip send-packet")
	case RIPInterfaceOptionReceivePacketDisabled:
		return strings.HasPrefix(line, "ip rip receive-packet") || strings.HasPrefix(line, "no ip rip receive-packet")
	case RIPInterfaceOptionSplitHorizonDisabled:
		return strings.HasPrefix(line, "ip rip split-horizon") || strings.HasPrefix(line, "no ip rip split-horizon")
	case RIPInterfaceOptionCiscoCompatibleAuth:
		return strings.HasPrefix(line, "ip rip authentication") || strings.HasPrefix(line, "no ip rip authentication")
	case RIPInterfaceOptionAuthenticationMD5, RIPInterfaceOptionAuthenticationText:
		return strings.HasPrefix(line, "ip rip authentication") || strings.HasPrefix(line, "no ip rip authentication")
	case RIPInterfaceOptionAuthenticationString:
		return strings.HasPrefix(line, "ip rip authentication") || strings.HasPrefix(line, "no ip rip authentication")
	case RIPInterfaceOptionAuthenticationKeyChain:
		return strings.HasPrefix(line, "ip rip authentication") || strings.HasPrefix(line, "no ip rip authentication")
	default:
		return false
	}
}

func ripVLAN1InterfaceLines(config string) []string {
	var lines []string
	inVLAN1 := false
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
		if strings.HasPrefix(lower, "ip rip ") || strings.HasPrefix(lower, "no ip rip ") {
			lines = append(lines, trimmed)
		}
	}
	return lines
}
