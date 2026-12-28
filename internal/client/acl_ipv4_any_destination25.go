package client

import (
	"fmt"
	"net/netip"
	"strings"
)

// ACLIPv4AnyDestination25Rule describes one permit from an IPv4 /25 source to any destination.
type ACLIPv4AnyDestination25Rule struct {
	Name   string
	Source string
}

// Validate checks the supported ACL name and canonical IPv4 /25 source prefix.
func (r ACLIPv4AnyDestination25Rule) Validate() error {
	if !aclNamePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid extended ACL name")
	}
	prefix, err := netip.ParsePrefix(r.Source)
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() != 25 || prefix != prefix.Masked() {
		return fmt.Errorf("source must be a canonical IPv4 /25 prefix")
	}
	return nil
}

// Command returns the exact firmware command confirmed for this rule form.
func (r ACLIPv4AnyDestination25Rule) Command() string {
	prefix, _ := netip.ParsePrefix(r.Source)
	return fmt.Sprintf("permit ip %s 255.255.255.128 any-destination", prefix.Addr())
}

// ACLIPv4AnyDestination25RuleState reports the sole configured ACL rule and safety status.
func (s *Switch) ACLIPv4AnyDestination25RuleState(name string) (string, bool, bool, error) {
	probe := ACLIPv4AnyDestination25Rule{Name: name, Source: "192.0.2.0/25"}
	if err := probe.Validate(); err != nil {
		return "", false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, false, fmt.Errorf("read running configuration: %w", err)
	}
	section := false
	aclExists := false
	safe := true
	rule := ""
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ip access-list ") {
			section = trimmed == "ip access-list extended "+name
			if section {
				aclExists = true
			}
			continue
		}
		if section && (trimmed == "!" || trimmed == "end" || trimmed == "exit") {
			section = false
			continue
		}
		if section && trimmed != "" {
			if rule != "" {
				safe = false
			} else {
				rule = trimmed
			}
		}
	}
	return rule, aclExists, safe, nil
}

// SetACLIPv4AnyDestination25Rule creates or safely removes one isolated /25 permit ACL.
func (s *Switch) SetACLIPv4AnyDestination25Rule(rule ACLIPv4AnyDestination25Rule, present bool) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	current, exists, safe, err := s.ACLIPv4AnyDestination25RuleState(rule.Name)
	if err != nil {
		return err
	}
	bound, err := s.ACLBound(rule.Name)
	if err != nil {
		return err
	}
	if present {
		if exists || bound {
			return fmt.Errorf("extended ACL %q already exists or is bound", rule.Name)
		}
		if err := s.client.Configure("config", "ip access-list extended "+rule.Name, rule.Command(), "end"); err != nil {
			return fmt.Errorf("create IPv4 /25 ACL rule: %w", err)
		}
		actual, exists, safe, err := s.ACLIPv4AnyDestination25RuleState(rule.Name)
		if err != nil || !exists || !safe || actual != rule.Command() {
			return fmt.Errorf("verify created IPv4 /25 ACL rule (exists=%t, safe=%t, rule=%q, err=%v)", exists, safe, actual, err)
		}
		return nil
	}
	if !exists {
		return nil
	}
	if !safe || current != rule.Command() || bound {
		return fmt.Errorf("refusing to remove changed or bound IPv4 /25 ACL %q", rule.Name)
	}
	if err := s.client.Configure("config", "ip access-list extended "+rule.Name, "no "+rule.Command(), "end"); err != nil {
		return fmt.Errorf("remove IPv4 /25 ACL rule: %w", err)
	}
	actual, exists, safe, err := s.ACLIPv4AnyDestination25RuleState(rule.Name)
	if err != nil || !exists || !safe || actual != "" {
		return fmt.Errorf("verify empty IPv4 /25 ACL before deletion (exists=%t, safe=%t, rule=%q, err=%v)", exists, safe, actual, err)
	}
	if err := s.client.Configure("config", "no ip access-list extended "+rule.Name, "end"); err != nil {
		return fmt.Errorf("delete empty IPv4 /25 ACL: %w", err)
	}
	_, exists, _, err = s.ACLIPv4AnyDestination25RuleState(rule.Name)
	if err != nil || exists {
		return fmt.Errorf("verify deleted IPv4 /25 ACL (exists=%t, err=%v)", exists, err)
	}
	return nil
}
