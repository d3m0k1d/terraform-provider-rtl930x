package client

import (
	"fmt"
	"strconv"
	"strings"
)

// Switch contains operations exposed by an RTL930x switch.
type Switch struct {
	client *Client
}

func (c *Client) Switch() *Switch {
	return &Switch{client: c}
}

func (s *Switch) Execute(command string) (string, error) {
	if s == nil || s.client == nil {
		return "", fmt.Errorf("execute switch command: client is not initialized")
	}
	return s.client.Execute(command)
}

func (s *Switch) ListVLANs() ([]VLAN, error) {
	output, err := s.Execute("show vlan")
	if err != nil {
		return nil, fmt.Errorf("list VLANs: %w", err)
	}
	vlans, err := parseVLANTable(output)
	if err != nil {
		return nil, fmt.Errorf("list VLANs: %w", err)
	}
	summary, err := s.Execute("show vlan summary")
	if err != nil {
		return nil, fmt.Errorf("read VLAN summary: %w", err)
	}
	if err := validateVLANCount(summary, len(vlans)); err != nil {
		return nil, fmt.Errorf("list VLANs: %w", err)
	}
	return vlans, nil
}

// VLANByID checks a VLAN with the switch's targeted lookup command.
func (s *Switch) VLANByID(id uint16) (VLAN, bool, error) {
	if id == 0 || id > 4094 {
		return VLAN{}, false, fmt.Errorf("lookup VLAN: invalid ID")
	}
	output, err := s.Execute(fmt.Sprintf("show vlan id %d", id))
	if err != nil {
		return VLAN{}, false, fmt.Errorf("lookup VLAN %d: %w", id, err)
	}
	vlan, found, err := parseVLANByID(output, id)
	if err != nil {
		return VLAN{}, false, fmt.Errorf("lookup VLAN %d: %w", id, err)
	}
	return vlan, found, nil
}

func parseVLANByID(output string, expectedID uint16) (VLAN, bool, error) {
	lines := strings.Split(output, "\n")
	header, table := false, false
	var found *VLAN
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if !header {
			if len(fields) >= 2 && fields[0] == "VLAN" && fields[1] == "Name" {
				header = true
				continue
			}
			return VLAN{}, false, fmt.Errorf("unrecognized VLAN lookup header")
		}
		if !table {
			if strings.HasPrefix(fields[0], "----") {
				table = true
				continue
			}
			return VLAN{}, false, fmt.Errorf("unrecognized VLAN lookup separator")
		}
		id, err := strconv.ParseUint(fields[0], 10, 16)
		if err != nil {
			if found != nil && strings.HasPrefix(line, " ") {
				continue
			}
			return VLAN{}, false, fmt.Errorf("invalid VLAN lookup row: %q", strings.TrimSpace(line))
		}
		if id < 1 || id > 4094 || len(fields) < 4 || uint16(id) != expectedID || found != nil {
			return VLAN{}, false, fmt.Errorf("invalid VLAN lookup row: %q", strings.TrimSpace(line))
		}
		vlan := VLAN{ID: uint16(id), Name: fields[1]}
		found = &vlan
	}
	if !header || !table {
		return VLAN{}, false, fmt.Errorf("incomplete or unrecognized VLAN lookup table")
	}
	if found == nil {
		return VLAN{}, false, nil
	}
	return *found, true, nil
}

func validateVLANCount(summary string, count int) error {
	const prefix = "Total Existing Vlan:"
	found := false
	for _, line := range strings.Split(summary, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		if found {
			return fmt.Errorf("duplicate VLAN total")
		}
		found = true
		total, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, prefix)))
		if err != nil || total < 1 || total > 4094 {
			return fmt.Errorf("invalid VLAN total")
		}
		if total != count {
			return fmt.Errorf("incomplete VLAN table: got %d entries, switch reports %d", count, total)
		}
	}
	if !found {
		return fmt.Errorf("missing VLAN total in summary")
	}
	return nil
}

func parseVLANTable(output string) ([]VLAN, error) {
	lines := strings.Split(output, "\n")
	header, table := false, false
	var vlans []VLAN
	seen := make(map[uint16]bool)
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if !header {
			if len(fields) >= 2 && fields[0] == "VLAN" && fields[1] == "Name" {
				header = true
			}
			continue
		}
		if !table {
			if strings.HasPrefix(fields[0], "----") {
				table = true
				continue
			}
			return nil, fmt.Errorf("unrecognized VLAN table separator")
		}
		if fields[0][0] >= '0' && fields[0][0] <= '9' {
			id, err := strconv.ParseUint(fields[0], 10, 16)
			if err != nil || id < 1 || id > 4094 || len(fields) < 4 || seen[uint16(id)] {
				return nil, fmt.Errorf("invalid VLAN table row: %q", strings.TrimSpace(line))
			}
			seen[uint16(id)] = true
			vlans = append(vlans, VLAN{ID: uint16(id), Name: fields[1]})
			continue
		}
		if len(vlans) == 0 || !strings.HasPrefix(line, " ") {
			return nil, fmt.Errorf("unrecognized VLAN table row: %q", strings.TrimSpace(line))
		}
	}
	if !header || !table || !seen[1] {
		return nil, fmt.Errorf("incomplete or unrecognized VLAN table")
	}
	return vlans, nil
}

func (s *Switch) ListVLANsRaw() (string, error) {
	return s.Execute("show vlan")
}

func (s *Switch) CreateVLAN(vlan VLAN) error {
	if vlan.ID == 0 || vlan.ID > 4094 || !validVLANName(vlan.Name) {
		return fmt.Errorf("create VLAN: invalid ID or name")
	}
	if _, err := s.Execute("config"); err != nil {
		return fmt.Errorf("enter configuration mode: %w", err)
	}
	_, err := s.Execute(fmt.Sprintf("vlan %d", vlan.ID))
	if err != nil {
		return fmt.Errorf("select VLAN %d: %w", vlan.ID, err)
	}
	_, err = s.Execute(fmt.Sprintf("name %s", vlan.Name))
	if err != nil {
		return fmt.Errorf("set VLAN %d name: %w", vlan.ID, err)
	}
	_, err = s.Execute("end")
	if err != nil {
		return fmt.Errorf("exit VLAN configuration: %w", err)
	}
	vlans, err := s.ListVLANs()
	if err != nil {
		return fmt.Errorf("verify VLAN %d: %w", vlan.ID, err)
	}
	for _, current := range vlans {
		if current.ID == vlan.ID {
			if current.Name != vlan.Name {
				return fmt.Errorf("VLAN %d name differs after configuration: got %q, want %q", vlan.ID, current.Name, vlan.Name)
			}
			return nil
		}
	}
	return fmt.Errorf("VLAN %d missing after configuration", vlan.ID)
}

func (s *Switch) DeleteVLAN(id uint16) error {
	if id <= 1 || id > 4094 {
		return fmt.Errorf("delete VLAN: invalid ID")
	}
	if _, err := s.Execute("config"); err != nil {
		return fmt.Errorf("enter configuration mode: %w", err)
	}
	if _, err := s.Execute(fmt.Sprintf("no vlan %d", id)); err != nil {
		return fmt.Errorf("delete VLAN %d: %w", id, err)
	}
	if _, err := s.Execute("end"); err != nil {
		return fmt.Errorf("exit configuration mode: %w", err)
	}
	vlans, err := s.ListVLANs()
	if err != nil {
		return fmt.Errorf("verify VLAN deletion: %w", err)
	}
	for _, vlan := range vlans {
		if vlan.ID == id {
			return fmt.Errorf("VLAN %d still exists after deletion; check for an associated VLAN interface", id)
		}
	}
	return nil
}

func validVLANName(name string) bool {
	if len(name) == 0 || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || r == '_' || r == '-') {
			return false
		}
	}
	return true
}

func parseVLANOutput(output string) []VLAN {
	var vlans []VLAN
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		var id uint16
		if _, err := fmt.Sscan(fields[0], &id); err != nil || id == 0 {
			continue
		}
		vlans = append(vlans, VLAN{ID: id, Name: fields[1]})
	}
	return vlans
}
