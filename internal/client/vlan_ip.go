package client

import (
	"fmt"
	"net"
	"net/netip"
	"strings"
)

// VLANIPv4 returns the configured IPv4 prefix, or an empty string when absent.
func (s *Switch) VLANIPv4(id uint16) (string, error) {
	if id < 1 || id > 4094 {
		return "", fmt.Errorf("invalid VLAN ID")
	}
	output, err := s.Execute(fmt.Sprintf("show running-config interface vlan %d", id))
	if err != nil {
		if strings.TrimSpace(output) == fmt.Sprintf("%% Can't find interface Vlan%d.", id) {
			return "", nil
		}
		return "", fmt.Errorf("read VLAN interface: %w", err)
	}
	return parseVLANIPv4(output, id)
}

func parseVLANIPv4(output string, id uint16) (string, error) {
	header := false
	address := ""
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == "interface" && fields[1] == fmt.Sprintf("Vlan%d", id) {
			header = true
		}
		if len(fields) >= 2 && fields[0] == "ip" && fields[1] == "address" {
			if len(fields) != 4 || address != "" {
				return "", fmt.Errorf("unsupported VLAN IP configuration: %q", strings.TrimSpace(line))
			}
			ip, err := netip.ParseAddr(fields[2])
			mask := net.ParseIP(fields[3]).To4()
			if err != nil || !ip.Is4() || mask == nil {
				return "", fmt.Errorf("invalid VLAN IPv4 configuration: %q", strings.TrimSpace(line))
			}
			bits, size := net.IPMask(mask).Size()
			if size != 32 {
				return "", fmt.Errorf("invalid VLAN IPv4 mask: %s", fields[3])
			}
			address = netip.PrefixFrom(ip, bits).String()
		}
	}
	if !header {
		return "", fmt.Errorf("unrecognized VLAN interface output")
	}
	return address, nil
}

// SetVLANIPv4 configures an IPv4 address in CIDR notation on a VLAN interface.
func (s *Switch) SetVLANIPv4(id uint16, cidr string) error {
	prefix, err := netip.ParsePrefix(cidr)
	if id < 1 || id > 4094 || err != nil || !prefix.Addr().Is4() || prefix.String() != cidr {
		return fmt.Errorf("invalid VLAN ID or IPv4 prefix")
	}
	mask := net.IP(net.CIDRMask(prefix.Bits(), 32)).String()
	if err := s.client.Configure("config", fmt.Sprintf("interface vlan %d", id), fmt.Sprintf("ip address %s %s", prefix.Addr(), mask), "end"); err != nil {
		return err
	}
	actual, err := s.VLANIPv4(id)
	if err != nil {
		return fmt.Errorf("verify VLAN IPv4: %w", err)
	}
	if actual != cidr {
		return fmt.Errorf("VLAN IPv4 differs after update: got %q, want %q", actual, cidr)
	}
	return nil
}

// ClearVLANIPv4 removes the primary IPv4 address, leaving the interface intact.
func (s *Switch) ClearVLANIPv4(id uint16) error {
	if id < 1 || id > 4094 {
		return fmt.Errorf("invalid VLAN ID")
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface vlan %d", id), "no ip address", "end"); err != nil {
		return err
	}
	actual, err := s.VLANIPv4(id)
	if err != nil {
		return fmt.Errorf("verify VLAN IPv4 removal: %w", err)
	}
	if actual != "" {
		return fmt.Errorf("VLAN IPv4 address %s remains after removal", actual)
	}
	return nil
}
