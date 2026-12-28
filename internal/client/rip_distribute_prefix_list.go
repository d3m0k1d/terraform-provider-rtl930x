package client

import (
	"fmt"
	"strings"
)

// RIPDistributePrefixList describes one process-level or tested Vlan1 prefix-list reference.
type RIPDistributePrefixList struct {
	PrefixList string
	Direction  string
	Interface  string
}

// Validate checks the supported process-level or Vlan1 prefix-list reference form.
func (p RIPDistributePrefixList) Validate() error {
	if !aclNamePattern.MatchString(p.PrefixList) {
		return fmt.Errorf("invalid RIP prefix-list name")
	}
	if p.Direction != "in" && p.Direction != "out" {
		return fmt.Errorf("RIP prefix-list direction must be in or out")
	}
	if p.Interface != "" && p.Interface != "Vlan1" {
		return fmt.Errorf("RIP prefix-list interface must be Vlan1 when specified")
	}
	return nil
}

// Command returns the exact supported RIP prefix-list command.
func (p RIPDistributePrefixList) Command() string {
	command := fmt.Sprintf("distribute-list prefix %s %s", p.PrefixList, p.Direction)
	if p.Interface != "" {
		command += " " + p.Interface
	}
	return command
}

// RIPDistributePrefixListState reports whether the exact supported reference exists.
func (s *Switch) RIPDistributePrefixListState(setting RIPDistributePrefixList) (processExists, configured bool, err error) {
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPDistributePrefixList(lines, setting)
	if err != nil {
		return false, false, err
	}
	return processExists, configured, nil
}

func parseRIPDistributePrefixList(lines []string, setting RIPDistributePrefixList) (bool, error) {
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "distribute-list" || fields[1] != "prefix" || fields[2] != setting.PrefixList {
			continue
		}
		if len(fields) != 4 && len(fields) != 5 {
			return false, fmt.Errorf("unsupported RIP prefix-list form for name %q", setting.PrefixList)
		}
		if fields[3] != "in" && fields[3] != "out" {
			return false, fmt.Errorf("unsupported RIP prefix-list form for name %q", setting.PrefixList)
		}
		iface := ""
		if len(fields) == 5 {
			if fields[4] != "Vlan1" {
				return false, fmt.Errorf("unsupported RIP prefix-list interface for name %q", setting.PrefixList)
			}
			iface = fields[4]
		}
		if fields[3] != setting.Direction || iface != setting.Interface {
			continue
		}
		if line != setting.Command() {
			return false, fmt.Errorf("unsupported RIP prefix-list form for name %q", setting.PrefixList)
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP prefix-list statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPDistributePrefixList creates or removes one exact supported reference.
func (s *Switch) SetRIPDistributePrefixList(setting RIPDistributePrefixList, present bool) error {
	return s.setRIPProcessStatement("RIP prefix-list", setting.Command(), present, func() (bool, bool, error) {
		return s.RIPDistributePrefixListState(setting)
	})
}
