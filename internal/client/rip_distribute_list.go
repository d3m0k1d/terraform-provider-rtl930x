package client

import (
	"fmt"
	"strings"
)

// RIPDistributeList describes one process-level or tested Vlan1 ACL filter for RIP routes.
type RIPDistributeList struct {
	AccessList string
	Direction  string
	Interface  string
}

// Validate checks the exact process-level or Vlan1 distribute-list form tested on firmware.
func (d RIPDistributeList) Validate() error {
	if !aclNamePattern.MatchString(d.AccessList) || strings.EqualFold(d.AccessList, "prefix") {
		return fmt.Errorf("invalid RIP distribute-list access-list name")
	}
	if d.Direction != "in" && d.Direction != "out" {
		return fmt.Errorf("RIP distribute-list direction must be in or out")
	}
	if d.Interface != "" && d.Interface != "Vlan1" {
		return fmt.Errorf("RIP distribute-list interface must be Vlan1 when specified")
	}
	return nil
}

// Command returns the exact tested RIP distribute-list command.
func (d RIPDistributeList) Command() string {
	command := "distribute-list " + d.AccessList + " " + d.Direction
	if d.Interface != "" {
		command += " " + d.Interface
	}
	return command
}

// RIPDistributeListState reports whether the exact process-level or Vlan1 ACL filter exists.
func (s *Switch) RIPDistributeListState(setting RIPDistributeList) (processExists, configured bool, err error) {
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPDistributeList(lines, setting)
	if err != nil {
		return false, false, err
	}
	return processExists, configured, nil
}

func parseRIPDistributeList(lines []string, setting RIPDistributeList) (bool, error) {
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "distribute-list" || fields[1] != setting.AccessList {
			continue
		}
		if len(fields) < 3 || (fields[2] != "in" && fields[2] != "out") {
			return false, fmt.Errorf("unsupported RIP distribute-list form for access list %q", setting.AccessList)
		}
		interfaceName := ""
		if len(fields) == 4 && fields[3] == "Vlan1" {
			interfaceName = fields[3]
		} else if len(fields) != 3 {
			return false, fmt.Errorf("unsupported RIP distribute-list form for access list %q", setting.AccessList)
		}
		if fields[2] != setting.Direction {
			continue
		}
		if interfaceName != setting.Interface || line != setting.Command() {
			return false, fmt.Errorf("unsupported RIP distribute-list form for access list %q", setting.AccessList)
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP distribute-list statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPDistributeList creates or removes one exact process-level or Vlan1 ACL filter.
func (s *Switch) SetRIPDistributeList(setting RIPDistributeList, present bool) error {
	return s.setRIPProcessStatement("RIP distribute-list", setting.Command(), present, func() (bool, bool, error) {
		return s.RIPDistributeListState(setting)
	})
}
