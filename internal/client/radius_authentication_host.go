package client

import (
	"fmt"
	"net/netip"
	"strings"
)

// RADIUSAuthenticationHost describes a bare RADIUS authentication server entry.
// Optional keys and server attributes are intentionally not managed.
type RADIUSAuthenticationHost struct {
	Address string
}

// Validate requires a canonical IP address for the server.
func (h RADIUSAuthenticationHost) Validate() error {
	address, err := netip.ParseAddr(h.Address)
	if err != nil || !address.Is4() || address.String() != h.Address {
		return fmt.Errorf("RADIUS authentication host must be a canonical IPv4 address")
	}
	return nil
}

// Command returns the exact bare RADIUS authentication host command.
func (h RADIUSAuthenticationHost) Command() string {
	return "radius-server authentication host " + h.Address
}

// RADIUSAuthenticationHostState reports whether the exact bare host exists.
func (s *Switch) RADIUSAuthenticationHostState(address string) (bool, error) {
	host := RADIUSAuthenticationHost{Address: address}
	if err := host.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRADIUSAuthenticationHost(config, host)
}

func parseRADIUSAuthenticationHost(config string, wanted RADIUSAuthenticationHost) (bool, error) {
	command := wanted.Command()
	configured := false
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimLeft(line, " \t") != line {
			continue
		}
		trimmed := strings.TrimSpace(line)
		fields := strings.Fields(trimmed)
		if len(fields) < 4 || !strings.EqualFold(fields[0], "radius-server") ||
			!strings.EqualFold(fields[1], "authentication") || !strings.EqualFold(fields[2], "host") || fields[3] != wanted.Address {
			continue
		}
		if trimmed != command {
			return false, fmt.Errorf("RADIUS authentication host has unsupported options")
		}
		if configured {
			return false, fmt.Errorf("duplicate RADIUS authentication host")
		}
		configured = true
	}
	return configured, nil
}

// SetRADIUSAuthenticationHost creates or removes the exact bare host entry.
func (s *Switch) SetRADIUSAuthenticationHost(host RADIUSAuthenticationHost, present bool) error {
	if err := host.Validate(); err != nil {
		return err
	}
	configured, err := s.RADIUSAuthenticationHostState(host.Address)
	if err != nil {
		return err
	}
	if configured == present {
		return fmt.Errorf("RADIUS authentication host state already matches requested presence")
	}
	command := host.Command()
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure RADIUS authentication host: %w", err)
	}
	actual, err := s.RADIUSAuthenticationHostState(host.Address)
	if err != nil {
		return fmt.Errorf("verify RADIUS authentication host: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RADIUS authentication host differs after configuration")
	}
	return nil
}
