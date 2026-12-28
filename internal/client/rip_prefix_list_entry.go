package client

import (
	"fmt"
	"net/netip"
	"strconv"
	"strings"
)

// RIPPrefixListEntry describes one tested prefix-list entry form. Firmware
// assigns sequence 5 to the first entry when no sequence is given.
type RIPPrefixListEntry struct {
	Name     string
	Prefix   string
	Action   string
	Sequence *int
	Ge       *int
	Le       *int
}

// Validate checks the supported name and canonical IPv4 prefix.
func (e RIPPrefixListEntry) Validate() error {
	if !aclNamePattern.MatchString(e.Name) {
		return fmt.Errorf("RIP prefix-list name must be 1–64 letters, digits, dot, underscore, or hyphen")
	}
	prefix, err := netip.ParsePrefix(e.Prefix)
	if err != nil || !prefix.Addr().Is4() || prefix != prefix.Masked() {
		return fmt.Errorf("RIP prefix-list entry must use a canonical IPv4 prefix")
	}
	if e.Action != "" && e.Action != "permit" && e.Action != "deny" {
		return fmt.Errorf("prefix-list action must be permit or deny")
	}
	if e.Sequence != nil && (*e.Sequence != 10 && *e.Sequence != 20 || e.action() != "permit" || e.Ge != nil || e.Le != nil) {
		return fmt.Errorf("tested explicit prefix-list sequences are 10 and 20 on a plain permit /24 entry")
	}
	if e.Ge != nil && e.Le != nil {
		if *e.Ge != 25 || *e.Le != 28 {
			return fmt.Errorf("the only tested combined prefix-list qualifiers are ge 25 le 28")
		}
	}
	if e.Action == "deny" {
		if e.Ge != nil && e.Le != nil {
			return fmt.Errorf("combined deny prefix-list modifiers are not supported")
		}
		if e.Ge != nil && *e.Ge != 25 {
			return fmt.Errorf("the only tested deny ge value is 25")
		}
		if e.Le != nil && *e.Le != 28 {
			return fmt.Errorf("the only tested deny le value is 28")
		}
	}
	if e.Prefix != "192.0.2.0/24" {
		return fmt.Errorf("tested prefix-list entries require the canonical 192.0.2.0/24 prefix")
	}
	if e.Ge != nil && *e.Ge != 25 && *e.Ge != 26 && *e.Ge != 27 && *e.Ge != 28 && *e.Ge != 29 && *e.Ge != 30 && *e.Ge != 31 && *e.Ge != 32 {
		return fmt.Errorf("tested prefix-list ge values must be 25 through 32")
	}
	if e.Le != nil && *e.Le != 24 && *e.Le != 25 && *e.Le != 26 && *e.Le != 27 && *e.Le != 28 && *e.Le != 32 {
		return fmt.Errorf("tested prefix-list le values must be 24, 25, 26, 27, 28, or 32")
	}
	return nil
}

func (e RIPPrefixListEntry) action() string {
	if e.Action == "" {
		return "permit"
	}
	return e.Action
}

// Command returns the exact supported prefix-list entry command.
func (e RIPPrefixListEntry) Command() string {
	command := fmt.Sprintf("ip prefix-list %s ", e.Name)
	if e.Sequence != nil {
		command += "seq " + strconv.Itoa(*e.Sequence) + " "
	}
	command += e.action() + " " + e.Prefix
	if e.Ge != nil {
		command += " ge " + strconv.Itoa(*e.Ge)
	}
	if e.Le != nil {
		command += " le " + strconv.Itoa(*e.Le)
	}
	return command
}

func (e RIPPrefixListEntry) readbackCommand() string {
	if e.Sequence != nil {
		return e.Command()
	}
	return strings.Replace(e.Command(), "ip prefix-list "+e.Name+" ", "ip prefix-list "+e.Name+" seq 5 ", 1)
}

func (e RIPPrefixListEntry) inverseCommand() string {
	return "no " + e.readbackCommand()
}

// RIPPrefixListEntryState reports the tested entry, rejecting all unowned lines
// under the same prefix-list name.
func (s *Switch) RIPPrefixListEntryState(entry RIPPrefixListEntry) (bool, error) {
	if err := entry.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRIPPrefixListEntry(config, entry)
}

func parseRIPPrefixListEntry(config string, entry RIPPrefixListEntry) (bool, error) {
	prefix := "ip prefix-list " + entry.Name + " "
	configured := false
	for _, line := range strings.Split(config, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, prefix) {
			continue
		}
		if configured || line != entry.readbackCommand() {
			return false, fmt.Errorf("RIP prefix-list contains unsupported or duplicate entries")
		}
		configured = true
	}
	return configured, nil
}

// SetRIPPrefixListEntry creates or removes the one tested entry and verifies
// its exact firmware readback and inverse.
func (s *Switch) SetRIPPrefixListEntry(entry RIPPrefixListEntry, present bool) error {
	if err := entry.Validate(); err != nil {
		return err
	}
	configured, err := s.RIPPrefixListEntryState(entry)
	if err != nil {
		return err
	}
	if present && configured {
		return fmt.Errorf("RIP prefix-list entry already exists")
	}
	if !present && !configured {
		return nil
	}
	command := entry.Command()
	if !present {
		command = entry.inverseCommand()
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("configure RIP prefix-list entry: %w", err)
	}
	actual, err := s.RIPPrefixListEntryState(entry)
	if err != nil {
		return fmt.Errorf("verify RIP prefix-list entry: %w", err)
	}
	if actual != present {
		return fmt.Errorf("RIP prefix-list entry differs after configuration")
	}
	return nil
}
