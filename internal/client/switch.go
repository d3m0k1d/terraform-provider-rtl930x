package client

import (
	"fmt"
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
	return parseVLANOutput(output), nil
}

func (s *Switch) ListVLANsRaw() (string, error) {
	return s.Execute("show vlan")
}

func (s *Switch) CreateVLAN(vlan VLAN) error {
	if vlan.ID == 0 || vlan.Name == "" {
		return fmt.Errorf("create VLAN: ID and name are required")
	}
	_, err := s.Execute(fmt.Sprintf("vlan %d", vlan.ID))
	if err != nil {
		return fmt.Errorf("select VLAN %d: %w", vlan.ID, err)
	}
	_, err = s.Execute(fmt.Sprintf("name %s", vlan.Name))
	if err != nil {
		return fmt.Errorf("set VLAN %d name: %w", vlan.ID, err)
	}
	_, err = s.Execute("exit")
	if err != nil {
		return fmt.Errorf("exit VLAN configuration: %w", err)
	}
	return nil
}

func (s *Switch) DeleteVLAN(id uint16) error {
	if id == 0 {
		return fmt.Errorf("delete VLAN: ID is required")
	}
	if _, err := s.Execute(fmt.Sprintf("no vlan %d", id)); err != nil {
		return fmt.Errorf("delete VLAN %d: %w", id, err)
	}
	return nil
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
