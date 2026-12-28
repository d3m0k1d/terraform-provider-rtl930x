package client

import (
	"fmt"
	"net/netip"
	"strings"
)

// RIPStaticAdvertisement describes the firmware's debugging-purpose route statement.
// It explicitly advertises a prefix from the RIP process and should be used with care.
type RIPStaticAdvertisement struct {
	Prefix string
}

// Validate checks that the advertised prefix is canonical IPv4.
func (r RIPStaticAdvertisement) Validate() error {
	prefix, err := netip.ParsePrefix(r.Prefix)
	if err != nil || !prefix.Addr().Is4() || prefix != prefix.Masked() {
		return fmt.Errorf("RIP route must be a canonical IPv4 prefix")
	}
	return nil
}

// Command returns the exact debugging-purpose RIP route command.
func (r RIPStaticAdvertisement) Command() string { return "route " + r.Prefix }

// RIPStaticAdvertisementState reports whether the exact route statement exists.
func (s *Switch) RIPStaticAdvertisementState(prefix string) (bool, bool, error) {
	setting := RIPStaticAdvertisement{Prefix: prefix}
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err := parseRIPStaticAdvertisement(lines, setting)
	return processExists, configured, err
}

func parseRIPStaticAdvertisement(lines []string, setting RIPStaticAdvertisement) (bool, error) {
	configured := false
	for _, line := range lines {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "route" {
			continue
		}
		if len(fields) < 2 || fields[1] != setting.Prefix {
			continue
		}
		if line != setting.Command() {
			return false, fmt.Errorf("unsupported RIP route form for prefix %q", setting.Prefix)
		}
		if configured {
			return false, fmt.Errorf("duplicate RIP route statement")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPStaticAdvertisement creates or removes one exact debugging-purpose route statement.
func (s *Switch) SetRIPStaticAdvertisement(setting RIPStaticAdvertisement, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	return s.setRIPProcessStatement("RIP route advertisement", setting.Command(), present, func() (bool, bool, error) {
		return s.RIPStaticAdvertisementState(setting.Prefix)
	})
}
