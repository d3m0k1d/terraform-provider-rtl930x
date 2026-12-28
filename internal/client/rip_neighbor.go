package client

import (
	"fmt"
	"net/netip"
)

type RIPNeighbor struct {
	Address string
}

// Validate checks that the neighbor is a canonical IPv4 address.
func (n RIPNeighbor) Validate() error {
	address, err := netip.ParseAddr(n.Address)
	if err != nil || !address.Is4() || address.String() != n.Address {
		return fmt.Errorf("neighbor must be a canonical IPv4 address")
	}
	return nil
}

// Command returns the exact RIP neighbor command.
func (n RIPNeighbor) Command() string {
	return "neighbor " + n.Address
}

// RIPNeighborState reports whether an exact IPv4 neighbor statement exists.
func (s *Switch) RIPNeighborState(address string) (processExists bool, configured bool, err error) {
	neighbor := RIPNeighbor{Address: address}
	if err := neighbor.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPNeighbor(lines, neighbor.Address)
	if err != nil {
		return processExists, false, err
	}
	return processExists, configured, nil
}

func parseRIPNeighbor(lines []string, address string) (bool, error) {
	wanted := "neighbor " + address
	configured := false
	for _, line := range lines {
		if line != wanted {
			continue
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP neighbor statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPNeighbor creates or removes one exact IPv4 neighbor statement.
func (s *Switch) SetRIPNeighbor(neighbor RIPNeighbor, present bool) error {
	if err := neighbor.Validate(); err != nil {
		return err
	}
	return s.setRIPProcessStatement("RIP neighbor", neighbor.Command(), present, func() (bool, bool, error) {
		processExists, configured, err := s.RIPNeighborState(neighbor.Address)
		return processExists, configured, err
	})
}
