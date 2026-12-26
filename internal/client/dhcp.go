package client

import (
	"fmt"
	"net"
	"net/netip"
	"regexp"
	"strings"
)

type DHCPPool struct {
	Name, Network, Router, DNS string
}

// DHCPServerEnabled reports whether the global DHCP service line is present.
func (s *Switch) DHCPServerEnabled() (bool, error) {
	output, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseDHCPServerEnabled(output)
}

func parseDHCPServerEnabled(output string) (bool, error) {
	trimmed := strings.TrimSpace(output)
	if !strings.HasPrefix(trimmed, "!\n") || !strings.HasSuffix(trimmed, "\nend") {
		return false, fmt.Errorf("incomplete or unrecognized running configuration")
	}
	enabled := false
	for _, line := range strings.Split(output, "\n") {
		line = strings.TrimSpace(line)
		if line == "service dhcp" {
			if enabled {
				return false, fmt.Errorf("duplicate DHCP service configuration")
			}
			enabled = true
		}
	}
	return enabled, nil
}

// SetDHCPServerEnabled changes the global DHCP service and verifies running-config.
func (s *Switch) SetDHCPServerEnabled(enabled bool) error {
	if s == nil || s.client == nil {
		return fmt.Errorf("set DHCP server: client is not initialized")
	}
	current, err := s.DHCPServerEnabled()
	if err != nil {
		return err
	}
	if current == enabled {
		return nil
	}
	command := "no service dhcp"
	if enabled {
		command = "service dhcp"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure DHCP server: %w", err)
	}
	actual, err := s.DHCPServerEnabled()
	if err != nil {
		return fmt.Errorf("verify DHCP server: %w", err)
	}
	if actual != enabled {
		return fmt.Errorf("DHCP server state differs after configuration")
	}
	return nil
}

var dhcpName = regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`)

func (p DHCPPool) Validate() error {
	network, err := netip.ParsePrefix(p.Network)
	if !dhcpName.MatchString(p.Name) || err != nil || !network.Addr().Is4() || network != network.Masked() || network.String() != p.Network || network.Bits() < 8 || network.Bits() > 30 {
		return fmt.Errorf("invalid pool name or IPv4 network (prefix must be /8 through /30)")
	}
	for _, value := range []string{p.Router, p.DNS} {
		ip, err := netip.ParseAddr(value)
		if err != nil || !ip.Is4() || ip.String() != value {
			return fmt.Errorf("invalid IPv4 router or DNS address")
		}
	}
	return nil
}

// DHCPPool reads a pool without changing the global DHCP server configuration.
func (s *Switch) DHCPPool(name string) (*DHCPPool, error) {
	if !dhcpName.MatchString(name) {
		return nil, fmt.Errorf("invalid DHCP pool name")
	}
	output, err := s.Execute("show running-config")
	if err != nil {
		return nil, fmt.Errorf("read running configuration: %w", err)
	}
	return parseDHCPPool(output, name)
}

func parseDHCPPool(output, name string) (*DHCPPool, error) {
	trimmed := strings.TrimSpace(output)
	if !strings.HasPrefix(trimmed, "!\n") || !strings.HasSuffix(trimmed, "\nend") {
		return nil, fmt.Errorf("incomplete or unrecognized running configuration")
	}
	var pool *DHCPPool
	inside, ended := false, false
	for _, line := range strings.Split(output, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 4 && fields[0] == "ip" && fields[1] == "dhcp" && fields[2] == "pool" && fields[3] == name {
			if pool != nil {
				return nil, fmt.Errorf("duplicate DHCP pool %s", name)
			}
			pool = &DHCPPool{Name: name}
			inside = true
			continue
		}
		if !inside {
			continue
		}
		if strings.TrimSpace(line) == "!" {
			inside = false
			ended = true
			continue
		}
		if len(fields) == 0 {
			continue
		}
		switch {
		case len(fields) == 3 && fields[0] == "network-address" && pool.Network == "":
			ip, err := netip.ParseAddr(fields[1])
			mask := net.ParseIP(fields[2]).To4()
			if err != nil || !ip.Is4() || mask == nil {
				return nil, fmt.Errorf("invalid DHCP network")
			}
			bits, size := net.IPMask(mask).Size()
			if size != 32 {
				return nil, fmt.Errorf("invalid DHCP netmask")
			}
			pool.Network = netip.PrefixFrom(ip, bits).String()
		case len(fields) == 2 && fields[0] == "default-router" && pool.Router == "":
			pool.Router = fields[1]
		case len(fields) == 2 && fields[0] == "dns-server" && pool.DNS == "":
			pool.DNS = fields[1]
		case len(fields) == 2 && fields[0] == "max-lease-time" && fields[1] == "infinite":
		default:
			return nil, fmt.Errorf("unsupported DHCP pool setting: %s", strings.TrimSpace(line))
		}
	}
	if pool != nil {
		if !ended {
			return nil, fmt.Errorf("incomplete DHCP pool output")
		}
		if err := pool.Validate(); err != nil {
			return nil, fmt.Errorf("unsupported DHCP pool configuration: %w", err)
		}
	}
	return pool, nil
}

// SetDHCPPool writes the supported pool settings and verifies the result.
func (s *Switch) SetDHCPPool(p DHCPPool) error {
	if err := p.Validate(); err != nil {
		return err
	}
	prefix, _ := netip.ParsePrefix(p.Network)
	if err := s.client.Configure("config", "ip dhcp pool "+p.Name, fmt.Sprintf("network %s %d", prefix.Addr(), prefix.Bits()), "default-router "+p.Router, "dns-server "+p.DNS, "end"); err != nil {
		return err
	}
	actual, err := s.DHCPPool(p.Name)
	if err != nil {
		return err
	}
	if actual == nil || *actual != p {
		return fmt.Errorf("DHCP pool differs after update")
	}
	return nil
}

// DeleteDHCPPool removes a named pool and verifies it is absent.
func (s *Switch) DeleteDHCPPool(name string) error {
	if !dhcpName.MatchString(name) {
		return fmt.Errorf("invalid DHCP pool name")
	}
	if err := s.client.Configure("config", "no ip dhcp pool "+name, "end"); err != nil {
		return err
	}
	actual, err := s.DHCPPool(name)
	if err != nil {
		return err
	}
	if actual != nil {
		return fmt.Errorf("DHCP pool remains after deletion")
	}
	return nil
}
