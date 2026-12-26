package client

import (
	"fmt"
	"net/netip"
	"strings"
)

// DHCPExclusion is one address or an inclusive IPv4 address range excluded from DHCP allocation.
type DHCPExclusion struct {
	Start string
	End   string
}

func (e DHCPExclusion) Validate() error {
	start, err := netip.ParseAddr(e.Start)
	if err != nil || !start.Is4() || start.String() != e.Start {
		return fmt.Errorf("invalid DHCP exclusion start address")
	}
	if e.End == "" {
		return nil
	}
	end, err := netip.ParseAddr(e.End)
	if err != nil || !end.Is4() || end.String() != e.End || start.Compare(end) > 0 {
		return fmt.Errorf("invalid DHCP exclusion end address")
	}
	return nil
}

// ID returns the stable Terraform import form for an exclusion.
func (e DHCPExclusion) ID() string {
	if e.End == "" {
		return e.Start
	}
	return e.Start + "-" + e.End
}

// DHCPExclusions reads configured DHCP exclusions without changing switch configuration.
func (s *Switch) DHCPExclusions() ([]DHCPExclusion, error) {
	output, err := s.Execute("show running-config")
	if err != nil {
		return nil, fmt.Errorf("read running configuration: %w", err)
	}
	return parseDHCPExclusions(output)
}

func parseDHCPExclusions(output string) ([]DHCPExclusion, error) {
	trimmed := strings.TrimSpace(output)
	if !strings.HasPrefix(trimmed, "!\n") || !strings.HasSuffix(trimmed, "\nend") {
		return nil, fmt.Errorf("incomplete or unrecognized running configuration")
	}
	var exclusions []DHCPExclusion
	seen := make(map[string]bool)
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) < 3 || fields[0] != "ip" || fields[1] != "dhcp" || fields[2] != "excluded-address" {
			continue
		}
		if len(fields) != 4 && len(fields) != 5 {
			return nil, fmt.Errorf("invalid DHCP excluded-address command: %q", strings.TrimSpace(line))
		}
		exclusion := DHCPExclusion{Start: fields[3]}
		if len(fields) == 5 {
			exclusion.End = fields[4]
		}
		if err := exclusion.Validate(); err != nil {
			return nil, fmt.Errorf("invalid DHCP exclusion %q: %w", strings.TrimSpace(line), err)
		}
		if seen[exclusion.ID()] {
			return nil, fmt.Errorf("duplicate DHCP exclusion %s", exclusion.ID())
		}
		seen[exclusion.ID()] = true
		exclusions = append(exclusions, exclusion)
	}
	return exclusions, nil
}

// SetDHCPExclusion adds an address or inclusive range and verifies it in running-config.
func (s *Switch) SetDHCPExclusion(exclusion DHCPExclusion) error {
	if err := exclusion.Validate(); err != nil {
		return err
	}
	command := "ip dhcp excluded-address " + exclusion.Start
	if exclusion.End != "" {
		command += " " + exclusion.End
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return err
	}
	exclusions, err := s.DHCPExclusions()
	if err != nil {
		return err
	}
	for _, current := range exclusions {
		if current == exclusion {
			return nil
		}
	}
	return fmt.Errorf("DHCP exclusion %s missing after configuration", exclusion.ID())
}

// DeleteDHCPExclusion removes an exact address or range and verifies it is absent.
func (s *Switch) DeleteDHCPExclusion(exclusion DHCPExclusion) error {
	if err := exclusion.Validate(); err != nil {
		return err
	}
	command := "no ip dhcp excluded-address " + exclusion.Start
	if exclusion.End != "" {
		command += " " + exclusion.End
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return err
	}
	exclusions, err := s.DHCPExclusions()
	if err != nil {
		return err
	}
	for _, current := range exclusions {
		if current == exclusion {
			return fmt.Errorf("DHCP exclusion %s remains after deletion", exclusion.ID())
		}
	}
	return nil
}
