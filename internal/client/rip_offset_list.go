package client

import (
	"fmt"
	"strings"
)

// RIPOffsetList describes one process-level or tested Vlan1 RIP metric offset for an ACL.
type RIPOffsetList struct {
	AccessList string
	Direction  string
	Metric     int
	Interface  string
}

// Validate checks the exact process-level offset-list form tested on firmware.
func (o RIPOffsetList) Validate() error {
	if !aclNamePattern.MatchString(o.AccessList) || strings.EqualFold(o.AccessList, "prefix") {
		return fmt.Errorf("invalid RIP offset-list access-list name")
	}
	if o.Direction != "in" && o.Direction != "out" {
		return fmt.Errorf("RIP offset-list direction must be in or out")
	}
	if o.Metric < 0 || o.Metric > 16 {
		return fmt.Errorf("RIP offset-list metric must be between 0 and 16")
	}
	if o.Interface != "" && o.Interface != "Vlan1" {
		return fmt.Errorf("RIP offset-list interface must be Vlan1 when specified")
	}
	return nil
}

// Command returns the exact supported RIP offset-list command.
func (o RIPOffsetList) Command() string {
	command := fmt.Sprintf("offset-list %s %s %d", o.AccessList, o.Direction, o.Metric)
	if o.Interface != "" {
		command += " " + o.Interface
	}
	return command
}

// RIPOffsetListState reports whether the exact supported offset-list exists.
func (s *Switch) RIPOffsetListState(setting RIPOffsetList) (processExists, configured bool, err error) {
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPOffsetList(lines, setting)
	if err != nil {
		return false, false, err
	}
	return processExists, configured, nil
}

func parseRIPOffsetList(lines []string, setting RIPOffsetList) (bool, error) {
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "offset-list" || fields[1] != setting.AccessList {
			continue
		}
		if (len(fields) != 4 && len(fields) != 5) || (fields[2] != "in" && fields[2] != "out") {
			return false, fmt.Errorf("unsupported RIP offset-list form for access list %q", setting.AccessList)
		}
		interfaceName := ""
		if len(fields) == 5 && fields[4] == "Vlan1" {
			interfaceName = fields[4]
		} else if len(fields) != 4 {
			return false, fmt.Errorf("unsupported RIP offset-list form for access list %q", setting.AccessList)
		}
		if fields[2] != setting.Direction || interfaceName != setting.Interface {
			continue
		}
		if line != setting.Command() {
			return false, fmt.Errorf("unsupported RIP offset-list form for access list %q", setting.AccessList)
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP offset-list statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPOffsetList creates or removes one exact supported offset-list.
func (s *Switch) SetRIPOffsetList(setting RIPOffsetList, present bool) error {
	return s.setRIPProcessStatement("RIP offset-list", setting.Command(), present, func() (bool, bool, error) {
		return s.RIPOffsetListState(setting)
	})
}
