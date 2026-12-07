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
