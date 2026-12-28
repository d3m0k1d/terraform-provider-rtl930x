package client

import (
	"fmt"
	"net/netip"
	"regexp"
	"strconv"
	"strings"
)

var (
	aclNamePattern      = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,64}$`)
	ethernetNamePattern = regexp.MustCompile(`(?i)^ethernet\s*1/0/([1-9][0-9]*)$`)
	validInterfaceModes = map[string]bool{"access": true, "hybrid": true, "trunk": true}
)

// StaticRoute describes an IPv4 route using the firmware's confirmed CLI form.
type StaticRoute struct {
	Destination string
	NextHop     string
}

// OSPFNetwork describes an IPv4 network-to-area association in one OSPF process.
type OSPFNetwork struct {
	ProcessID uint16
	Prefix    string
	Area      string
}

// RIPNetworkStatement describes one IPv4 prefix enabled for RIP updates.
type RIPNetworkStatement struct {
	Prefix string
}

// Validate checks that the RIP network is a canonical IPv4 prefix.
func (n RIPNetworkStatement) Validate() error {
	prefix, err := netip.ParsePrefix(n.Prefix)
	if err != nil || !prefix.Addr().Is4() || prefix != prefix.Masked() {
		return fmt.Errorf("RIP network must be a canonical IPv4 prefix")
	}
	return nil
}

// Command returns the firmware-confirmed RIP network statement.
func (n RIPNetworkStatement) Command() string {
	return "network " + n.Prefix
}

// ACLIPv4AnyRule describes one unbound extended ACL rule matching all IPv4 traffic.
type ACLIPv4AnyRule struct {
	Name   string
	Action string
}

// ACLIPv4PrefixRule describes one permit rule between two IPv4 /24 networks.
type ACLIPv4PrefixRule struct {
	Name        string
	Source      string
	Destination string
}

// ACLIPv4TCPDestinationPortRule describes one permit rule from an IPv4 /24
// source to any destination on one TCP destination port.
type ACLIPv4TCPDestinationPortRule struct {
	Name            string
	Source          string
	DestinationPort int
}

// Validate checks a canonical IPv4 /24 source and the firmware's single-port range.
func (r ACLIPv4TCPDestinationPortRule) Validate() error {
	if !aclNamePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid extended ACL name")
	}
	prefix, err := netip.ParsePrefix(r.Source)
	if err != nil || !prefix.Addr().Is4() || prefix.Bits() != 24 || prefix != prefix.Masked() {
		return fmt.Errorf("TCP destination-port rule source must be a canonical IPv4 /24 prefix")
	}
	if r.DestinationPort < 0 || r.DestinationPort > 65535 {
		return fmt.Errorf("TCP destination port must be between 0 and 65535")
	}
	return nil
}

// Command returns the exact single-destination-port ACL command.
func (r ACLIPv4TCPDestinationPortRule) Command() string {
	return fmt.Sprintf("permit tcp %s 255.255.255.0 any-destination d-port %d", strings.TrimSuffix(r.Source, "/24"), r.DestinationPort)
}

// Validate checks the confirmed extended ACL source-to-destination /24 form.
func (r ACLIPv4PrefixRule) Validate() error {
	if !aclNamePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid extended ACL name")
	}
	for label, value := range map[string]string{"source": r.Source, "destination": r.Destination} {
		prefix, err := netip.ParsePrefix(value)
		if err != nil || !prefix.Addr().Is4() || prefix.Bits() != 24 || prefix != prefix.Masked() {
			return fmt.Errorf("ACL %s must be a canonical IPv4 /24 network", label)
		}
	}
	return nil
}

func (r ACLIPv4PrefixRule) command() string {
	source := strings.TrimSuffix(r.Source, "/24")
	destination := strings.TrimSuffix(r.Destination, "/24")
	return fmt.Sprintf("permit ip %s 255.255.255.0 %s 255.255.255.0", source, destination)
}

// Command returns the firmware CLI command for the confirmed /24 permit rule.
func (r ACLIPv4PrefixRule) Command() string { return r.command() }

// ACLIPv4PrefixRuleState reports whether a named ACL contains only the requested prefix rule.
func (s *Switch) ACLIPv4PrefixRuleState(name string) (string, bool, bool, error) {
	probe := ACLIPv4PrefixRule{Name: name, Source: "192.0.2.0/24", Destination: "198.51.100.0/24"}
	if err := probe.Validate(); err != nil {
		return "", false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, false, fmt.Errorf("read running configuration: %w", err)
	}
	section := false
	exists := false
	safe := true
	var rule string
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ip access-list ") {
			section = trimmed == "ip access-list extended "+name
			if section {
				exists = true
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
				continue
			}
			rule = trimmed
		}
	}
	return rule, exists, safe, nil
}

// SetACLIPv4PrefixRule creates or removes an isolated extended ACL with one confirmed /24 permit rule.
func (s *Switch) SetACLIPv4PrefixRule(rule ACLIPv4PrefixRule, present bool) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	current, exists, safe, err := s.ACLIPv4PrefixRuleState(rule.Name)
	if err != nil {
		return err
	}
	if present {
		if exists {
			return fmt.Errorf("extended ACL %q already exists; refusing to alter an existing ACL", rule.Name)
		}
		bound, err := s.ACLBound(rule.Name)
		if err != nil {
			return err
		}
		if bound {
			return fmt.Errorf("extended ACL name %q is already referenced by an interface", rule.Name)
		}
		if err := s.client.Configure("config", "ip access-list extended "+rule.Name, rule.command(), "end"); err != nil {
			return fmt.Errorf("set IPv4 prefix ACL rule: %w", err)
		}
	} else {
		if !exists {
			return nil
		}
		if !safe || current != rule.command() {
			return fmt.Errorf("extended ACL %q is no longer the isolated managed prefix rule", rule.Name)
		}
		bound, err := s.ACLBound(rule.Name)
		if err != nil {
			return err
		}
		if bound {
			return fmt.Errorf("extended ACL %q is still bound to an interface; refusing to delete it", rule.Name)
		}
		if err := s.client.Configure("config", "ip access-list extended "+rule.Name, "no "+rule.command(), "end"); err != nil {
			return fmt.Errorf("remove IPv4 prefix ACL rule: %w", err)
		}
		actual, exists, safe, err := s.ACLIPv4PrefixRuleState(rule.Name)
		if err != nil || !exists || !safe || actual != "" {
			return fmt.Errorf("verify empty IPv4 prefix ACL before deletion (rule=%q exists=%t safe=%t err=%v)", actual, exists, safe, err)
		}
		if err := s.client.Configure("config", "no ip access-list extended "+rule.Name, "end"); err != nil {
			return fmt.Errorf("remove empty IPv4 prefix ACL: %w", err)
		}
	}
	actual, exists, safe, err := s.ACLIPv4PrefixRuleState(rule.Name)
	if err != nil {
		return fmt.Errorf("verify IPv4 prefix ACL rule: %w", err)
	}
	if present && (!exists || !safe || actual != rule.command()) || !present && exists {
		return fmt.Errorf("IPv4 prefix ACL rule state differs after configuration")
	}
	return nil
}

// ACLIPv4TCPDestinationPortRuleState reports the sole ACL entry and whether it is safe to manage.
func (s *Switch) ACLIPv4TCPDestinationPortRuleState(name string) (string, bool, bool, error) {
	probe := ACLIPv4TCPDestinationPortRule{Name: name, Source: "192.0.2.0/24", DestinationPort: 443}
	if err := probe.Validate(); err != nil {
		return "", false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, false, fmt.Errorf("read running configuration: %w", err)
	}
	section := false
	exists := false
	safe := true
	entry := ""
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "ip access-list ") {
			section = trimmed == "ip access-list extended "+name
			if section {
				exists = true
			}
			continue
		}
		if section && (trimmed == "!" || trimmed == "end" || trimmed == "exit") {
			section = false
			continue
		}
		if section && trimmed != "" {
			if entry != "" {
				safe = false
				continue
			}
			entry = trimmed
		}
	}
	return entry, exists, safe, nil
}

// SetACLIPv4TCPDestinationPortRule manages one isolated TCP single-port ACL rule.
func (s *Switch) SetACLIPv4TCPDestinationPortRule(rule ACLIPv4TCPDestinationPortRule, present bool) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	current, exists, safe, err := s.ACLIPv4TCPDestinationPortRuleState(rule.Name)
	if err != nil {
		return err
	}
	if present {
		if exists {
			return fmt.Errorf("extended ACL %q already exists", rule.Name)
		}
		bound, err := s.ACLBound(rule.Name)
		if err != nil {
			return err
		}
		if bound {
			return fmt.Errorf("extended ACL name %q is already bound", rule.Name)
		}
		if err := s.client.Configure("config", "ip access-list extended "+rule.Name, rule.Command(), "end"); err != nil {
			return fmt.Errorf("create TCP destination-port %d ACL rule: %w", rule.DestinationPort, err)
		}
		actual, exists, safe, err := s.ACLIPv4TCPDestinationPortRuleState(rule.Name)
		if err != nil || !exists || !safe || actual != rule.Command() {
			return fmt.Errorf("verify TCP destination-port %d ACL rule (entry=%q, exists=%t, safe=%t, err=%v)", rule.DestinationPort, actual, exists, safe, err)
		}
		return nil
	}
	if !exists || !safe || current != rule.Command() {
		return fmt.Errorf("TCP destination-port %d ACL rule state differs from requested state", rule.DestinationPort)
	}
	bound, err := s.ACLBound(rule.Name)
	if err != nil {
		return err
	}
	if bound {
		return fmt.Errorf("refusing to delete bound extended ACL %q", rule.Name)
	}
	if err := s.client.Configure("config", "ip access-list extended "+rule.Name, "no "+rule.Command(), "end"); err != nil {
		return fmt.Errorf("remove TCP destination-port %d ACL rule: %w", rule.DestinationPort, err)
	}
	entry, exists, safe, err := s.ACLIPv4TCPDestinationPortRuleState(rule.Name)
	if err != nil || !exists || !safe || entry != "" {
		return fmt.Errorf("verify empty TCP destination-port %d ACL (entry=%q, exists=%t, safe=%t, err=%v)", rule.DestinationPort, entry, exists, safe, err)
	}
	if err := s.client.Configure("config", "no ip access-list extended "+rule.Name, "end"); err != nil {
		return fmt.Errorf("delete empty TCP destination-port %d ACL: %w", rule.DestinationPort, err)
	}
	_, exists, _, err = s.ACLIPv4TCPDestinationPortRuleState(rule.Name)
	if err != nil || exists {
		return fmt.Errorf("verify TCP destination-port %d ACL deletion (exists=%t, err=%v)", rule.DestinationPort, exists, err)
	}
	return nil
}

// Validate checks an extended ACL name and a supported wildcard rule action.
func (r ACLIPv4AnyRule) Validate() error {
	if !aclNamePattern.MatchString(r.Name) {
		return fmt.Errorf("invalid extended ACL name")
	}
	if r.Action != "permit" && r.Action != "deny" {
		return fmt.Errorf("ACL action must be permit or deny")
	}
	return nil
}

func (r ACLIPv4AnyRule) command() string {
	return r.Action + " ip any any"
}

// ACLIPv4AnyRuleState reports the action and whether the ACL is safe to manage.
// A safe ACL contains exactly one wildcard rule and is not bound to any interface.
func (s *Switch) ACLIPv4AnyRuleState(name string) (string, bool, bool, error) {
	probe := ACLIPv4AnyRule{Name: name, Action: "permit"}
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
	action := ""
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
			if trimmed != "permit ip any any" && trimmed != "deny ip any any" &&
				trimmed != "permit ip any-source any-destination" && trimmed != "deny ip any-source any-destination" {
				safe = false
				continue
			}
			if action != "" {
				safe = false
				continue
			}
			action = strings.Fields(trimmed)[0]
		}
	}
	return action, aclExists, safe, nil
}

// ACLBound reports whether a named extended ACL is attached to any interface.
func (s *Switch) ACLBound(name string) (bool, error) {
	probe := ACLIPv4AnyRule{Name: name, Action: "permit"}
	if err := probe.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	for _, line := range strings.Split(config, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) >= 4 && fields[0] == "ip" && fields[1] == "access-group" && fields[2] == name && (fields[3] == "in" || fields[3] == "out") {
			return true, nil
		}
	}
	return false, nil
}

// ACLBindingExists reports whether the named ACL is bound inbound on a port.
func (s *Switch) ACLBindingExists(port uint16, name string) (bool, error) {
	if port == 0 {
		return false, fmt.Errorf("port must be between 1 and 65535")
	}
	probe := ACLIPv4AnyRule{Name: name, Action: "permit"}
	if err := probe.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	binding, present, err := ethernetPortACLBinding(config, port)
	if err != nil {
		return false, err
	}
	return present && binding == name, nil
}

// SetACLBinding adds or removes an inbound ACL binding on a physical port.
func (s *Switch) SetACLBinding(port uint16, name string, present bool) error {
	if port == 0 {
		return fmt.Errorf("port must be between 1 and 65535")
	}
	probe := ACLIPv4AnyRule{Name: name, Action: "permit"}
	if err := probe.Validate(); err != nil {
		return err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return fmt.Errorf("read running configuration: %w", err)
	}
	aclExists := configHasLine(config, "ip access-list extended "+name)
	if present && !aclExists {
		return fmt.Errorf("extended ACL %q does not exist", name)
	}
	currentBinding, current, err := ethernetPortACLBinding(config, port)
	if err != nil {
		return err
	}
	if current && currentBinding != name {
		return fmt.Errorf("ethernet port %d already has inbound ACL %q bound", port, currentBinding)
	}
	if current != present {
		command := "ip access-group " + name + " in"
		if !present {
			command = "no " + command
		}
		if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
			return fmt.Errorf("set port ACL binding: %w", err)
		}
	}
	actual, err := s.ACLBindingExists(port, name)
	if err != nil {
		return fmt.Errorf("verify port ACL binding: %w", err)
	}
	if actual != present {
		return fmt.Errorf("port ACL binding state differs after configuration")
	}
	return nil
}

func ethernetPortACLBinding(config string, port uint16) (string, bool, error) {
	var binding string
	inPort := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "interface ") {
			match := ethernetNamePattern.FindStringSubmatch(strings.TrimPrefix(strings.ToLower(trimmed), "interface "))
			id := uint64(0)
			if len(match) == 2 {
				id, _ = strconv.ParseUint(match[1], 10, 16)
			}
			inPort = uint16(id) == port
			continue
		}
		if !inPort || !strings.HasPrefix(trimmed, "ip access-group ") {
			continue
		}
		fields := strings.Fields(trimmed)
		if len(fields) != 4 || fields[3] != "in" {
			continue
		}
		if binding != "" {
			return "", false, fmt.Errorf("multiple inbound ACL bindings on Ethernet port %d", port)
		}
		binding = fields[2]
	}
	return binding, binding != "", nil
}

func configHasLine(config, wanted string) bool {
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimSpace(line) == wanted {
			return true
		}
	}
	return false
}

// SetACLIPv4AnyRule creates or removes an isolated extended ACL with one wildcard rule.
// The ACL is intentionally not bound to an interface by this operation.
func (s *Switch) SetACLIPv4AnyRule(rule ACLIPv4AnyRule, present bool) error {
	if err := rule.Validate(); err != nil {
		return err
	}
	current, exists, safe, err := s.ACLIPv4AnyRuleState(rule.Name)
	if err != nil {
		return err
	}
	if present {
		if exists {
			return fmt.Errorf("extended ACL %q already exists; refusing to alter an existing ACL", rule.Name)
		}
		if !safe {
			return fmt.Errorf("extended ACL name %q is already referenced by an interface; refusing to create it", rule.Name)
		}
		if err := s.client.Configure("config", "ip access-list extended "+rule.Name, rule.command(), "end"); err != nil {
			return fmt.Errorf("set IPv4 ACL rule: %w", err)
		}
	} else {
		if !exists {
			return nil
		}
		if !safe || current != rule.Action {
			return fmt.Errorf("extended ACL %q is no longer an isolated managed rule; refusing to delete it", rule.Name)
		}
		bound, err := s.ACLBound(rule.Name)
		if err != nil {
			return err
		}
		if bound {
			return fmt.Errorf("extended ACL %q is still bound to an interface; refusing to delete it", rule.Name)
		}
		if err := s.client.Configure("config", "no ip access-list extended "+rule.Name, "end"); err != nil {
			return fmt.Errorf("remove IPv4 ACL rule: %w", err)
		}
	}
	actual, exists, safe, err := s.ACLIPv4AnyRuleState(rule.Name)
	if err != nil {
		return fmt.Errorf("verify IPv4 ACL rule: %w", err)
	}
	if present && (!exists || !safe || actual != rule.Action) || !present && exists {
		return fmt.Errorf("IPv4 ACL rule state differs after configuration")
	}
	return nil
}

// Validate checks the confirmed OSPF network prefix and area formats.
func (n OSPFNetwork) Validate() error {
	if n.ProcessID == 0 {
		return fmt.Errorf("OSPF process ID must be between 1 and 65535")
	}
	prefix, err := netip.ParsePrefix(n.Prefix)
	if err != nil || !prefix.Addr().Is4() || prefix != prefix.Masked() {
		return fmt.Errorf("invalid canonical IPv4 OSPF network prefix")
	}
	if _, err := strconv.ParseUint(n.Area, 10, 32); err == nil {
		return nil
	}
	area, err := netip.ParseAddr(n.Area)
	if err != nil || !area.Is4() || area.String() != n.Area {
		return fmt.Errorf("OSPF area must be a uint32 or canonical IPv4 address")
	}
	return nil
}

func (n OSPFNetwork) command() string {
	return fmt.Sprintf("network %s area %s", n.Prefix, n.Area)
}

// OSPFNetworkArea returns the configured area for a network in a process.
func (s *Switch) OSPFNetworkArea(processID uint16, prefix string) (string, bool, error) {
	probe := OSPFNetwork{ProcessID: processID, Prefix: prefix, Area: "0"}
	if err := probe.Validate(); err != nil {
		return "", false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, fmt.Errorf("read running configuration: %w", err)
	}
	section := false
	wantedProcess := fmt.Sprintf("router ospf %d", processID)
	wantedPrefix := "network " + prefix + " area "
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "router ospf ") {
			section = trimmed == wantedProcess
			continue
		}
		if section && strings.HasPrefix(trimmed, wantedPrefix) {
			area := strings.TrimPrefix(trimmed, wantedPrefix)
			if area == "" {
				return "", false, fmt.Errorf("empty OSPF area in running configuration")
			}
			if err := (OSPFNetwork{ProcessID: processID, Prefix: prefix, Area: area}).Validate(); err != nil {
				return "", false, err
			}
			return area, true, nil
		}
	}
	return "", false, nil
}

// SetOSPFNetwork creates or removes a network-area association and verifies it.
func (s *Switch) SetOSPFNetwork(network OSPFNetwork, present bool) error {
	if err := network.Validate(); err != nil {
		return err
	}
	command := network.command()
	if !present {
		command = "no network " + network.Prefix
	}
	if err := s.client.Configure("config", fmt.Sprintf("router ospf %d", network.ProcessID), command, "end"); err != nil {
		return fmt.Errorf("set OSPF network: %w", err)
	}
	area, exists, err := s.OSPFNetworkArea(network.ProcessID, network.Prefix)
	if err != nil {
		return fmt.Errorf("verify OSPF network: %w", err)
	}
	if exists != present || (present && area != network.Area) {
		return fmt.Errorf("OSPF network state differs after configuration")
	}
	return nil
}

// Validate checks a destination prefix and IPv4 next hop or null0 discard route.
func (r StaticRoute) Validate() error {
	prefix, err := netip.ParsePrefix(r.Destination)
	if err != nil || !prefix.Addr().Is4() || prefix != prefix.Masked() {
		return fmt.Errorf("invalid IPv4 destination prefix")
	}
	if r.NextHop == "null0" {
		return nil
	}
	nextHop, err := netip.ParseAddr(r.NextHop)
	if err != nil || !nextHop.Is4() || nextHop.String() != r.NextHop {
		return fmt.Errorf("next hop must be a canonical IPv4 address or null0")
	}
	return nil
}

func (r StaticRoute) command() string {
	return "ip route " + r.Destination + " " + r.NextHop
}

// StaticRouteExists checks for the exact route in running configuration.
func (s *Switch) StaticRouteExists(route StaticRoute) (bool, error) {
	if err := route.Validate(); err != nil {
		return false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	wanted := strings.Fields(route.command())
	for _, line := range strings.Split(config, "\n") {
		fields := strings.Fields(line)
		if len(fields) == len(wanted) || len(fields) == len(wanted)+1 {
			matches := true
			for i := range wanted {
				if fields[i] != wanted[i] {
					matches = false
					break
				}
			}
			if matches && len(fields) == len(wanted)+1 {
				distance, err := strconv.Atoi(fields[len(wanted)])
				matches = err == nil && distance >= 1 && distance <= 255
			}
			if matches {
				return true, nil
			}
		}
	}
	return false, nil
}

// SetStaticRoute creates or removes an IPv4 route using its confirmed inverse.
func (s *Switch) SetStaticRoute(route StaticRoute, present bool) error {
	if err := route.Validate(); err != nil {
		return err
	}
	command := route.command()
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("set static route: %w", err)
	}
	actual, err := s.StaticRouteExists(route)
	if err != nil {
		return fmt.Errorf("verify static route: %w", err)
	}
	if actual != present {
		return fmt.Errorf("static route state differs after configuration")
	}
	return nil
}

// OSPFProcessExists checks whether an OSPF process line is present.
func (s *Switch) OSPFProcessExists(id uint16) (bool, error) {
	if id == 0 {
		return false, fmt.Errorf("OSPF process ID must be between 1 and 65535")
	}
	return s.configHasExactLine(fmt.Sprintf("router ospf %d", id))
}

// RIPProcessState reports whether the global RIP process exists and is empty.
// The provider manages only the process toggle; it refuses to take over or
// remove a process containing other RIP settings.
func (s *Switch) RIPProcessState() (bool, bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, false, fmt.Errorf("read running configuration: %w", err)
	}
	exists, empty := parseRIPProcessConfig(config)
	return exists, empty, nil
}

// RIPNetworkState reports whether an exact prefix statement exists in RIP.
func (s *Switch) RIPNetworkState(prefix string) (bool, bool, error) {
	network := RIPNetworkStatement{Prefix: prefix}
	if err := network.Validate(); err != nil {
		return false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, false, fmt.Errorf("read running configuration: %w", err)
	}
	exists, statement, err := parseRIPNetworkConfig(config, network.Command())
	return exists, statement, err
}

// SetRIPNetwork creates or removes one exact prefix statement in an existing RIP process.
func (s *Switch) SetRIPNetwork(network RIPNetworkStatement, present bool) error {
	if err := network.Validate(); err != nil {
		return err
	}
	processExists, _, err := s.RIPProcessState()
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist; create it before managing network statements")
	}

	exists, statement, err := s.RIPNetworkState(network.Prefix)
	if err != nil {
		return err
	}
	if present && exists && statement {
		return fmt.Errorf("RIP network %q already exists", network.Prefix)
	}
	if !present && (!exists || !statement) {
		return nil
	}

	command := network.Command()
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("set RIP network statement: %w", err)
	}

	if _, _, err := s.RIPProcessState(); err != nil {
		return fmt.Errorf("verify RIP process after network change: %w", err)
	}
	actualProcess, actualStatement, err := s.RIPNetworkState(network.Prefix)
	if err != nil {
		return fmt.Errorf("verify RIP network statement: %w", err)
	}
	if !actualProcess || actualStatement != present {
		return fmt.Errorf("RIP network state differs after configuration")
	}
	return nil
}

func parseRIPNetworkConfig(config, wanted string) (processExists, statementExists bool, err error) {
	inRIP := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "router ") {
			inRIP = lower == "router rip"
			processExists = processExists || inRIP
			continue
		}
		if !inRIP || trimmed == "" {
			continue
		}
		if trimmed == "!" || lower == "end" {
			inRIP = false
			continue
		}
		if trimmed == wanted {
			if statementExists {
				return processExists, false, fmt.Errorf("duplicate RIP network statement %q", wanted)
			}
			statementExists = true
		}
	}
	return processExists, statementExists, nil
}

func parseRIPProcessConfig(config string) (exists bool, empty bool) {
	inRIP := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "router ") {
			inRIP = lower == "router rip"
			if inRIP {
				if !exists {
					exists = true
					empty = true
				}
			}
			continue
		}
		if !inRIP || trimmed == "" {
			continue
		}
		if trimmed == "!" || lower == "end" {
			inRIP = false
			continue
		}
		empty = false
	}
	return exists, empty
}

// SetRIPProcess creates or removes an empty global RIP process and verifies the result.
func (s *Switch) SetRIPProcess(present bool) error {
	exists, empty, err := s.RIPProcessState()
	if err != nil {
		return err
	}
	if present {
		if exists {
			return fmt.Errorf("RIP process already exists")
		}
	} else {
		if !exists {
			return nil
		}
		if !empty {
			return fmt.Errorf("refusing to remove RIP process with additional configuration")
		}
	}

	command := "router rip"
	if !present {
		command = "no router rip"
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("set RIP process: %w", err)
	}
	actual, actualEmpty, err := s.RIPProcessState()
	if err != nil {
		return fmt.Errorf("verify RIP process: %w", err)
	}
	if actual != present || (present && !actualEmpty) {
		return fmt.Errorf("RIP process state differs after configuration")
	}
	return nil
}

// SetOSPFProcess creates or removes an empty OSPF process.
func (s *Switch) SetOSPFProcess(id uint16, present bool) error {
	if id == 0 {
		return fmt.Errorf("OSPF process ID must be between 1 and 65535")
	}
	command := fmt.Sprintf("router ospf %d", id)
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("set OSPF process: %w", err)
	}
	actual, err := s.OSPFProcessExists(id)
	if err != nil {
		return fmt.Errorf("verify OSPF process: %w", err)
	}
	if actual != present {
		return fmt.Errorf("OSPF process state differs after configuration")
	}
	return nil
}

// ACLExists checks for an extended ACL declaration by exact name.
func (s *Switch) ACLExists(name string) (bool, error) {
	if !aclNamePattern.MatchString(name) {
		return false, fmt.Errorf("invalid extended ACL name")
	}
	return s.configHasExactLine("ip access-list extended " + name)
}

// SetEmptyACL creates or removes an extended ACL with no entries or bindings.
func (s *Switch) SetEmptyACL(name string, present bool) error {
	if !aclNamePattern.MatchString(name) {
		return fmt.Errorf("invalid extended ACL name")
	}
	command := "ip access-list extended " + name
	if !present {
		command = "no " + command
	}
	if err := s.client.Configure("config", command, "end"); err != nil {
		return fmt.Errorf("set extended ACL: %w", err)
	}
	actual, err := s.ACLExists(name)
	if err != nil {
		return fmt.Errorf("verify extended ACL: %w", err)
	}
	if actual != present {
		return fmt.Errorf("extended ACL state differs after configuration")
	}
	return nil
}

// EthernetPortModeExists checks the effective configured mode for one port.
func (s *Switch) EthernetPortModeExists(port uint16, mode string) (bool, error) {
	if port == 0 || !validInterfaceModes[mode] {
		return false, fmt.Errorf("invalid Ethernet port or mode")
	}
	actual, err := s.EthernetPortMode(port)
	if err != nil {
		return false, err
	}
	return actual == mode, nil
}

// EthernetPortMode reads the configured access, hybrid, or trunk mode for one port.
// It returns an empty mode when no explicit switchport mode is present.
func (s *Switch) EthernetPortMode(port uint16) (string, error) {
	if port == 0 {
		return "", fmt.Errorf("invalid Ethernet port")
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", fmt.Errorf("read running configuration: %w", err)
	}
	section := false
	mode := ""
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "interface ") {
			section = false
			match := ethernetNamePattern.FindStringSubmatch(strings.TrimPrefix(strings.ToLower(trimmed), "interface "))
			if len(match) == 2 {
				id, _ := strconv.ParseUint(match[1], 10, 16)
				section = uint16(id) == port
			}
			continue
		}
		if section && strings.HasPrefix(trimmed, "switchport mode ") {
			found := strings.TrimPrefix(trimmed, "switchport mode ")
			if found == "trunk allow-null" {
				found = "trunk"
			}
			if !validInterfaceModes[found] || mode != "" {
				return "", fmt.Errorf("unrecognized or duplicate switchport mode for Ethernet port %d", port)
			}
			mode = found
		}
	}
	return mode, nil
}

// SetEthernetPortMode configures one physical port mode; empty mode removes it.
func (s *Switch) SetEthernetPortMode(port uint16, mode string) error {
	if port == 0 || (mode != "" && !validInterfaceModes[mode]) {
		return fmt.Errorf("invalid Ethernet port or mode")
	}
	interfaceName := fmt.Sprintf("interface ethernet 1/0/%d", port)
	command := "no switchport mode"
	if mode != "" {
		command = "switchport mode " + mode
	}
	if err := s.client.Configure("config", interfaceName, command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port mode: %w", err)
	}
	actual, err := s.EthernetPortMode(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port mode: %w", err)
	}
	if actual != mode {
		return fmt.Errorf("ethernet port mode differs after configuration: got %q, want %q", actual, mode)
	}
	return nil
}

// EthernetPortAccessVLAN returns the configured access VLAN, defaulting to VLAN 1.
func (s *Switch) EthernetPortAccessVLAN(port uint16) (uint16, error) {
	if port == 0 {
		return 0, fmt.Errorf("invalid Ethernet port")
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return 0, fmt.Errorf("read running configuration: %w", err)
	}
	vlan := uint16(1)
	found := false
	for _, line := range ethernetPortConfigLines(config, port) {
		if !strings.HasPrefix(line, "switchport access vlan ") {
			continue
		}
		if found {
			return 0, fmt.Errorf("duplicate access VLAN for Ethernet port %d", port)
		}
		value, parseErr := strconv.ParseUint(strings.TrimPrefix(line, "switchport access vlan "), 10, 16)
		if parseErr != nil || value < 1 || value > 4094 {
			return 0, fmt.Errorf("invalid access VLAN for Ethernet port %d", port)
		}
		vlan, found = uint16(value), true
	}
	return vlan, nil
}

// SetEthernetPortAccessVLAN configures one access VLAN; VLAN 1 is the default.
func (s *Switch) SetEthernetPortAccessVLAN(port, vlan uint16) error {
	if port == 0 || vlan < 1 || vlan > 4094 {
		return fmt.Errorf("invalid Ethernet port or access VLAN")
	}
	command := fmt.Sprintf("switchport access vlan %d", vlan)
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port access VLAN: %w", err)
	}
	actual, err := s.EthernetPortAccessVLAN(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port access VLAN: %w", err)
	}
	if actual != vlan {
		return fmt.Errorf("ethernet port access VLAN differs after configuration: got %d, want %d", actual, vlan)
	}
	return nil
}

// ClearEthernetPortAccessVLAN restores the switch's default access VLAN.
func (s *Switch) ClearEthernetPortAccessVLAN(port uint16) error {
	if port == 0 {
		return fmt.Errorf("invalid Ethernet port")
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), "no switchport access vlan", "end"); err != nil {
		return fmt.Errorf("clear Ethernet port access VLAN: %w", err)
	}
	actual, err := s.EthernetPortAccessVLAN(port)
	if err != nil {
		return fmt.Errorf("verify cleared Ethernet port access VLAN: %w", err)
	}
	if actual != 1 {
		return fmt.Errorf("ethernet port access VLAN did not return to default: got %d", actual)
	}
	return nil
}

// EthernetPortTrunkAllowedVLAN reads a single numeric allowed VLAN if configured.
// An unconfigured allowed list has the switch default of all VLANs.
func (s *Switch) EthernetPortTrunkAllowedVLAN(port uint16) (string, bool, error) {
	if port == 0 {
		return "", false, fmt.Errorf("invalid Ethernet port")
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", false, fmt.Errorf("read running configuration: %w", err)
	}
	value := "all"
	explicit := false
	for _, line := range ethernetPortConfigLines(config, port) {
		switch {
		case strings.HasPrefix(line, "switchport trunk allowed vlan "):
			if explicit {
				return "", false, fmt.Errorf("duplicate trunk allowed VLAN configuration for Ethernet port %d", port)
			}
			value = strings.TrimSpace(strings.TrimPrefix(line, "switchport trunk allowed vlan "))
			if value == "" {
				return "", false, fmt.Errorf("empty trunk allowed VLAN configuration for Ethernet port %d", port)
			}
			explicit = true
		case line == "switchport mode trunk allow-null":
			if explicit {
				return "", false, fmt.Errorf("conflicting trunk allowed VLAN configuration for Ethernet port %d", port)
			}
			value, explicit = "none", true
		}
	}
	return value, explicit, nil
}

// SetEthernetPortTrunkAllowedVLAN manages exactly one numeric VLAN or restores the default all-VLAN list.
func (s *Switch) SetEthernetPortTrunkAllowedVLAN(port, vlan uint16, present bool) error {
	if port == 0 || vlan < 1 || vlan > 4094 {
		return fmt.Errorf("invalid Ethernet port or trunk allowed VLAN")
	}
	mode, err := s.EthernetPortMode(port)
	if err != nil {
		return fmt.Errorf("read Ethernet port mode: %w", err)
	}
	if mode != "trunk" {
		return fmt.Errorf("ethernet port %d must be in trunk mode", port)
	}
	command := "no switchport trunk allowed vlan"
	if present {
		command = fmt.Sprintf("switchport trunk allowed vlan %d", vlan)
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port trunk allowed VLAN: %w", err)
	}
	actual, explicit, err := s.EthernetPortTrunkAllowedVLAN(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port trunk allowed VLAN: %w", err)
	}
	if present && (!explicit || actual != strconv.FormatUint(uint64(vlan), 10)) {
		return fmt.Errorf("ethernet port trunk allowed VLAN differs after configuration: got %q", actual)
	}
	if !present && (explicit || actual != "all") {
		return fmt.Errorf("ethernet port trunk allowed VLAN did not return to default: got %q", actual)
	}
	return nil
}

// SetEthernetPortTrunkAllowedVLANRange manages one inclusive numeric VLAN range.
func (s *Switch) SetEthernetPortTrunkAllowedVLANRange(port, start, end uint16, present bool) error {
	if port == 0 || start < 1 || end > 4094 || start >= end {
		return fmt.Errorf("invalid Ethernet port or trunk VLAN range")
	}
	mode, err := s.EthernetPortMode(port)
	if err != nil {
		return fmt.Errorf("read Ethernet port mode: %w", err)
	}
	if mode != "trunk" {
		return fmt.Errorf("ethernet port %d must be in trunk mode", port)
	}
	token := fmt.Sprintf("%d-%d", start, end)
	command := "no switchport trunk allowed vlan"
	if present {
		command = "switchport trunk allowed vlan " + token
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port trunk VLAN range: %w", err)
	}
	actual, explicit, err := s.EthernetPortTrunkAllowedVLAN(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port trunk VLAN range: %w", err)
	}
	if (present && (!explicit || actual != token)) || (!present && (explicit || actual != "all")) {
		return fmt.Errorf("ethernet port trunk VLAN range state differs after configuration")
	}
	return nil
}

// EthernetPortAdminEnabled reports whether a port is administratively enabled.
func (s *Switch) EthernetPortAdminEnabled(port uint16) (bool, error) {
	if port == 0 {
		return false, fmt.Errorf("invalid Ethernet port")
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	enabled := true
	for _, line := range ethernetPortConfigLines(config, port) {
		if line == "shutdown" {
			if !enabled {
				return false, fmt.Errorf("duplicate shutdown state for Ethernet port %d", port)
			}
			enabled = false
		}
	}
	return enabled, nil
}

// SetEthernetPortAdminEnabled applies shutdown or no shutdown to one port.
func (s *Switch) SetEthernetPortAdminEnabled(port uint16, enabled bool) error {
	if port == 0 {
		return fmt.Errorf("invalid Ethernet port")
	}
	command := "shutdown"
	if enabled {
		command = "no shutdown"
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port administrative state: %w", err)
	}
	actual, err := s.EthernetPortAdminEnabled(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port administrative state: %w", err)
	}
	if actual != enabled {
		return fmt.Errorf("ethernet port administrative state differs after configuration")
	}
	return nil
}

// EthernetPortDescription reads a port's configured description or an empty string.
func (s *Switch) EthernetPortDescription(port uint16) (string, error) {
	if port == 0 {
		return "", fmt.Errorf("invalid Ethernet port")
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return "", fmt.Errorf("read running configuration: %w", err)
	}
	description := ""
	found := false
	for _, line := range ethernetPortConfigLines(config, port) {
		if !strings.HasPrefix(line, "description ") {
			continue
		}
		if found {
			return "", fmt.Errorf("duplicate description for Ethernet port %d", port)
		}
		description = strings.TrimPrefix(line, "description ")
		found = true
	}
	return description, nil
}

// SetEthernetPortDescription sets a port description; an empty value removes it.
func (s *Switch) SetEthernetPortDescription(port uint16, description string) error {
	if port == 0 || len(description) > 200 || strings.ContainsAny(description, "\r\n") {
		return fmt.Errorf("invalid Ethernet port or description")
	}
	command := "no description"
	if description != "" {
		command = "description " + description
	}
	if err := s.client.Configure("config", fmt.Sprintf("interface ethernet 1/0/%d", port), command, "end"); err != nil {
		return fmt.Errorf("set Ethernet port description: %w", err)
	}
	actual, err := s.EthernetPortDescription(port)
	if err != nil {
		return fmt.Errorf("verify Ethernet port description: %w", err)
	}
	if actual != description {
		return fmt.Errorf("ethernet port description differs after configuration")
	}
	return nil
}

func ethernetPortConfigLines(config string, port uint16) []string {
	var lines []string
	inPort := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "interface ") {
			match := ethernetNamePattern.FindStringSubmatch(strings.TrimPrefix(strings.ToLower(trimmed), "interface "))
			id := uint64(0)
			if len(match) == 2 {
				id, _ = strconv.ParseUint(match[1], 10, 16)
			}
			inPort = uint16(id) == port
			continue
		}
		if inPort && trimmed != "" && trimmed != "!" && !strings.EqualFold(trimmed, "end") {
			lines = append(lines, trimmed)
		}
	}
	return lines
}

func (s *Switch) configHasExactLine(wanted string) (bool, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, fmt.Errorf("read running configuration: %w", err)
	}
	for _, line := range strings.Split(config, "\n") {
		if strings.TrimSpace(line) == wanted {
			return true, nil
		}
	}
	return false, nil
}
