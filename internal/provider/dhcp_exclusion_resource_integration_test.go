//go:build integration

package provider

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"golang.org/x/crypto/ssh"
)

func TestDHCPExclusionResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &dhcpExclusionResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &dhcpExclusionModel{
		Start: types.StringValue("192.0.2.10"),
		End:   types.StringValue("192.0.2.20"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got := fixture.snapshot(); len(got) != 1 || got[0] != "ip dhcp excluded-address 192.0.2.10 192.0.2.20" {
		t.Fatalf("configuration after create = %v", got)
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("delete diagnostics: %v", deleteResp.Diagnostics)
	}
	if got := fixture.snapshot(); len(got) != 0 {
		t.Fatalf("configuration after delete = %v; want no exclusions", got)
	}
}

type dhcpExclusionFixture struct {
	port                           uint16
	mu                             sync.Mutex
	exclusions                     []string
	routes                         []string
	prefixListEntries              map[string]string
	portModes                      map[uint16]string
	accessVLANs                    map[uint16]uint16
	trunkAllowed                   map[uint16]string
	adminDisabled                  map[uint16]bool
	portDescriptions               map[uint16]string
	activePort                     uint16
	ospfNetworks                   map[string]string
	activeOSPF                     uint16
	ripProcess                     bool
	radiusAuthenticationHosts      []string
	radiusServerTimeout            *int
	radiusServerRetransmit         *int
	radiusServerDeadTime           *int
	ripNetworks                    []string
	ripRoutes                      []string
	ripNeighbors                   []string
	ripVersion                     int
	ripDefaultMetric               int
	ripTimers                      *client.RIPTimers
	ripReceiveBufferSize           *client.RIPReceiveBufferSize
	ripMaximumPrefix               *client.RIPMaximumPrefix
	ripDistance                    *client.RIPDistance
	ripDefaultInformation          bool
	ripPassiveVLAN1                bool
	ripRedistributeConnected       bool
	ripRedistributeConnectedMetric *int
	ripRedistributeStatic          bool
	ripRedistributeStaticMetric    *int
	ripRedistributions             []string
	ripDistributeLists             []string
	ripDistributePrefixLists       []string
	ripOffsetLists                 []string
	ripVLAN1SendVersion            string
	ripVLAN1ReceiveVersion         string
	ripVLAN1OptionLines            []string
	activeRIP                      bool
	activeVLAN1                    bool
	acls                           map[string][]string
	activeACL                      string
	aclBindings                    map[uint16]string
	keyChains                      map[string][]int
	activeKeyChain                 string
	serverOption82                 bool
	relayOption82                  bool
	dhcpServer                     bool
}

func newDHCPExclusionFixture(t *testing.T) *dhcpExclusionFixture {
	t.Helper()
	_, key, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	signer, err := ssh.NewSignerFromKey(key)
	if err != nil {
		t.Fatal(err)
	}
	config := &ssh.ServerConfig{NoClientAuth: true}
	config.AddHostKey(signer)
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = listener.Close() })
	fixture := &dhcpExclusionFixture{port: uint16(listener.Addr().(*net.TCPAddr).Port), portModes: make(map[uint16]string), accessVLANs: make(map[uint16]uint16), trunkAllowed: make(map[uint16]string), adminDisabled: make(map[uint16]bool), portDescriptions: make(map[uint16]string), ospfNetworks: make(map[string]string), acls: make(map[string][]string), aclBindings: make(map[uint16]string), keyChains: make(map[string][]int), prefixListEntries: make(map[string]string)}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				return
			}
			go fixture.serve(conn, config)
		}
	}()
	return fixture
}

func commandHasIPv4PrefixPermit(command string) bool {
	fields := strings.Fields(command)
	if len(fields) != 6 || fields[0] != "permit" || fields[1] != "ip" ||
		fields[3] != "255.255.255.0" || fields[5] != "255.255.255.0" {
		return false
	}
	source := net.ParseIP(fields[2])
	destination := net.ParseIP(fields[4])
	return source != nil && source.To4() != nil && destination != nil && destination.To4() != nil
}

func commandHasIPv4TCPDestinationPortPermit(command string) bool {
	fields := strings.Fields(command)
	if len(fields) != 7 || fields[0] != "permit" || fields[1] != "tcp" || fields[3] != "255.255.255.0" || fields[4] != "any-destination" || fields[5] != "d-port" {
		return false
	}
	ip := net.ParseIP(fields[2])
	port, err := strconv.Atoi(fields[6])
	return ip != nil && ip.To4() != nil && err == nil && port >= 0 && port <= 65535
}

func commandHasIPv4AnyDestination25Permit(command string) bool {
	fields := strings.Fields(command)
	return len(fields) == 5 && fields[0] == "permit" && fields[1] == "ip" &&
		net.ParseIP(fields[2]).To4() != nil && fields[3] == "255.255.255.128" &&
		fields[4] == "any-destination"
}

func (f *dhcpExclusionFixture) snapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.exclusions...)
}

func (f *dhcpExclusionFixture) routeSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.routes...)
}

func (f *dhcpExclusionFixture) prefixListEntrySnapshot(name string) (string, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	entry, exists := f.prefixListEntries[name]
	return entry, exists
}

func (f *dhcpExclusionFixture) keyChainSnapshot(name string) ([]int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	keys, exists := f.keyChains[name]
	return append([]int(nil), keys...), exists
}

func (f *dhcpExclusionFixture) portMode(port uint16) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.portModes[port]
}

func (f *dhcpExclusionFixture) portAccessVLAN(port uint16) uint16 {
	f.mu.Lock()
	defer f.mu.Unlock()
	if vlan := f.accessVLANs[port]; vlan != 0 {
		return vlan
	}
	return 1
}

func (f *dhcpExclusionFixture) portTrunkAllowed(port uint16) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.trunkAllowed[port]
}

func (f *dhcpExclusionFixture) portIsAdminDisabled(port uint16) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.adminDisabled[port]
}

func (f *dhcpExclusionFixture) portDescription(port uint16) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.portDescriptions[port]
}

func (f *dhcpExclusionFixture) ospfSnapshot() map[string]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	result := make(map[string]string, len(f.ospfNetworks))
	for key, area := range f.ospfNetworks {
		result[key] = area
	}
	return result
}

func (f *dhcpExclusionFixture) ripProcessSnapshot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripProcess
}

func (f *dhcpExclusionFixture) ripNetworkSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripNetworks...)
}

func (f *dhcpExclusionFixture) radiusAuthenticationHostSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.radiusAuthenticationHosts...)
}

func (f *dhcpExclusionFixture) radiusServerTimeoutSnapshot() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.radiusServerTimeout == nil {
		return 0, false
	}
	return *f.radiusServerTimeout, true
}

func (f *dhcpExclusionFixture) radiusServerRetransmitSnapshot() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.radiusServerRetransmit == nil {
		return 0, false
	}
	return *f.radiusServerRetransmit, true
}

func (f *dhcpExclusionFixture) radiusServerDeadTimeSnapshot() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.radiusServerDeadTime == nil {
		return 0, false
	}
	return *f.radiusServerDeadTime, true
}

func (f *dhcpExclusionFixture) ripRouteSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripRoutes...)
}

func (f *dhcpExclusionFixture) ripNeighborSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripNeighbors...)
}

func (f *dhcpExclusionFixture) ripDefaultMetricSnapshot() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripDefaultMetric
}

func (f *dhcpExclusionFixture) ripVersionSnapshot() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripVersion
}

func (f *dhcpExclusionFixture) ripTimersSnapshot() *client.RIPTimers {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripTimers == nil {
		return nil
	}
	copy := *f.ripTimers
	return &copy
}

func (f *dhcpExclusionFixture) ripReceiveBufferSizeSnapshot() *client.RIPReceiveBufferSize {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripReceiveBufferSize == nil {
		return nil
	}
	copy := *f.ripReceiveBufferSize
	return &copy
}

func (f *dhcpExclusionFixture) ripMaximumPrefixSnapshot() *client.RIPMaximumPrefix {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripMaximumPrefix == nil {
		return nil
	}
	copy := *f.ripMaximumPrefix
	return &copy
}

func (f *dhcpExclusionFixture) ripDistanceSnapshot() *client.RIPDistance {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripDistance == nil {
		return nil
	}
	copy := *f.ripDistance
	return &copy
}

func (f *dhcpExclusionFixture) ripPassiveVLAN1Snapshot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripPassiveVLAN1
}

func (f *dhcpExclusionFixture) ripRedistributeConnectedSnapshot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripRedistributeConnected
}

func (f *dhcpExclusionFixture) ripRedistributeConnectedMetricSnapshot() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripRedistributeConnectedMetric == nil {
		return 0, false
	}
	return *f.ripRedistributeConnectedMetric, true
}

func (f *dhcpExclusionFixture) ripRedistributeStaticSnapshot() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.ripRedistributeStatic
}

func (f *dhcpExclusionFixture) ripRedistributeStaticMetricSnapshot() (int, bool) {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.ripRedistributeStaticMetric == nil {
		return 0, false
	}
	return *f.ripRedistributeStaticMetric, true
}

func (f *dhcpExclusionFixture) ripRedistributionSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripRedistributions...)
}

func (f *dhcpExclusionFixture) ripDistributeListSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripDistributeLists...)
}

func (f *dhcpExclusionFixture) ripDistributePrefixListSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripDistributePrefixLists...)
}

func (f *dhcpExclusionFixture) ripOffsetListSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.ripOffsetLists...)
}

func (f *dhcpExclusionFixture) ripVLAN1InterfaceVersionSnapshot(direction string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	if direction == "send" {
		return f.ripVLAN1SendVersion
	}
	return f.ripVLAN1ReceiveVersion
}

func (f *dhcpExclusionFixture) ripVLAN1OptionSnapshot() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	lines := append([]string(nil), f.ripVLAN1OptionLines...)
	for i, line := range lines {
		if strings.HasPrefix(line, "ip rip authentication string ") {
			lines[i] = "ip rip authentication string <redacted>"
		}
	}
	return lines
}

func (f *dhcpExclusionFixture) aclSnapshot(name string) []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]string(nil), f.acls[name]...)
}

func (f *dhcpExclusionFixture) aclBinding(port uint16) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.aclBindings[port]
}

func (f *dhcpExclusionFixture) relayOptionEnabled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.relayOption82
}

func (f *dhcpExclusionFixture) dhcpServerEnabled() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.dhcpServer
}

func (f *dhcpExclusionFixture) serve(conn net.Conn, config *ssh.ServerConfig) {
	defer conn.Close()
	server, channels, requests, err := ssh.NewServerConn(conn, config)
	if err != nil {
		return
	}
	defer server.Close()
	go ssh.DiscardRequests(requests)
	for channelRequest := range channels {
		channel, requests, err := channelRequest.Accept()
		if err != nil {
			return
		}
		go func() {
			defer channel.Close()
			go func() {
				for req := range requests {
					req.Reply(true, nil)
				}
			}()
			fmt.Fprint(channel, "fixture#")
			scanner := bufio.NewScanner(channel)
			for scanner.Scan() {
				output := f.execute(strings.TrimSpace(scanner.Text()))
				fmt.Fprintf(channel, "%sfixture#", output)
			}
		}()
	}
}

func (f *dhcpExclusionFixture) execute(command string) string {
	f.mu.Lock()
	defer f.mu.Unlock()
	switch {
	case command == "config":
		return ""
	case command == "end":
		f.activeOSPF = 0
		f.activeRIP = false
		f.activeVLAN1 = false
		f.activeKeyChain = ""
		return ""
	case command == "show running-config":
		lines := append([]string{"!"}, f.exclusions...)
		lines = append(lines, f.routes...)
		for _, host := range f.radiusAuthenticationHosts {
			lines = append(lines, host)
		}
		if f.radiusServerTimeout != nil {
			lines = append(lines, fmt.Sprintf("radius-server timeout %d", *f.radiusServerTimeout))
		}
		if f.radiusServerRetransmit != nil {
			lines = append(lines, fmt.Sprintf("radius-server retransmit %d", *f.radiusServerRetransmit))
		}
		if f.radiusServerDeadTime != nil {
			lines = append(lines, fmt.Sprintf("radius-server dead-time %d", *f.radiusServerDeadTime))
		}
		for _, entry := range f.prefixListEntries {
			lines = append(lines, entry)
		}
		for name, keys := range f.keyChains {
			lines = append(lines, "key chain "+name)
			for _, keyID := range keys {
				lines = append(lines, fmt.Sprintf(" key %d", keyID))
			}
			lines = append(lines, "!")
		}
		if f.ripProcess {
			lines = append(lines, "router rip")
			if f.ripVersion != 0 {
				lines = append(lines, fmt.Sprintf(" version %d", f.ripVersion))
			}
			for _, network := range f.ripNetworks {
				lines = append(lines, " "+network)
			}
			for _, route := range f.ripRoutes {
				lines = append(lines, " "+route)
			}
			for _, neighbor := range f.ripNeighbors {
				lines = append(lines, " "+neighbor)
			}
			if f.ripDefaultMetric != 0 {
				lines = append(lines, fmt.Sprintf(" default-metric %d", f.ripDefaultMetric))
			}
			if f.ripTimers != nil {
				lines = append(lines, " "+f.ripTimers.Command())
			}
			if f.ripReceiveBufferSize != nil {
				lines = append(lines, " "+f.ripReceiveBufferSize.Command())
			}
			if f.ripMaximumPrefix != nil {
				lines = append(lines, " "+f.ripMaximumPrefix.Command())
			}
			if f.ripDistance != nil {
				lines = append(lines, " "+f.ripDistance.Command())
			}
			if f.ripDefaultInformation {
				lines = append(lines, " default-information originate")
			}
			if f.ripPassiveVLAN1 {
				lines = append(lines, " passive-interface Vlan1")
			}
			if f.ripRedistributeConnected {
				lines = append(lines, " redistribute connected")
			}
			if f.ripRedistributeConnectedMetric != nil {
				lines = append(lines, fmt.Sprintf(" redistribute connected metric %d", *f.ripRedistributeConnectedMetric))
			}
			if f.ripRedistributeStatic {
				lines = append(lines, " redistribute static")
			}
			if f.ripRedistributeStaticMetric != nil {
				lines = append(lines, fmt.Sprintf(" redistribute static metric %d", *f.ripRedistributeStaticMetric))
			}
			for _, redistribution := range f.ripRedistributions {
				lines = append(lines, " "+redistribution)
			}
			for _, distributeList := range f.ripDistributeLists {
				lines = append(lines, " "+distributeList)
			}
			for _, prefixList := range f.ripDistributePrefixLists {
				lines = append(lines, " "+prefixList)
			}
			for _, offsetList := range f.ripOffsetLists {
				lines = append(lines, " "+offsetList)
			}
			lines = append(lines, "!")
		}
		for key, area := range f.ospfNetworks {
			parts := strings.SplitN(key, "|", 2)
			if len(parts) == 2 {
				lines = append(lines, "router ospf "+parts[0], " network "+parts[1]+" area "+area, "!")
			}
		}
		for port, mode := range f.portModes {
			lines = append(lines, fmt.Sprintf("interface ethernet 1/0/%d", port), " switchport mode "+mode)
			if vlan := f.accessVLANs[port]; vlan != 0 {
				lines = append(lines, fmt.Sprintf(" switchport access vlan %d", vlan))
			}
			if vlan := f.trunkAllowed[port]; vlan != "" {
				lines = append(lines, " switchport trunk allowed vlan "+vlan)
			}
			if f.adminDisabled[port] {
				lines = append(lines, " shutdown")
			}
			if description := f.portDescriptions[port]; description != "" {
				lines = append(lines, " description "+description)
			}
			if name := f.aclBindings[port]; name != "" {
				lines = append(lines, " ip access-group "+name+" in")
			}
			lines = append(lines, "!")
		}
		for port, vlan := range f.accessVLANs {
			if _, hasMode := f.portModes[port]; !hasMode {
				lines = append(lines, fmt.Sprintf("interface ethernet 1/0/%d", port), fmt.Sprintf(" switchport access vlan %d", vlan))
				if f.adminDisabled[port] {
					lines = append(lines, " shutdown")
				}
				if description := f.portDescriptions[port]; description != "" {
					lines = append(lines, " description "+description)
				}
				lines = append(lines, "!")
			}
		}
		for port := range f.adminDisabled {
			if f.adminDisabled[port] {
				if _, hasMode := f.portModes[port]; !hasMode && f.accessVLANs[port] == 0 {
					lines = append(lines, fmt.Sprintf("interface ethernet 1/0/%d", port), " shutdown")
					if description := f.portDescriptions[port]; description != "" {
						lines = append(lines, " description "+description)
					}
					lines = append(lines, "!")
				}
			}
		}
		for port, description := range f.portDescriptions {
			if description != "" && f.portModes[port] == "" && f.accessVLANs[port] == 0 && !f.adminDisabled[port] {
				lines = append(lines, fmt.Sprintf("interface ethernet 1/0/%d", port), " description "+description, "!")
			}
		}
		for port, name := range f.aclBindings {
			if _, hasMode := f.portModes[port]; !hasMode {
				lines = append(lines, fmt.Sprintf("interface ethernet 1/0/%d", port), " ip access-group "+name+" in", "!")
			}
		}
		if f.ripVLAN1SendVersion != "" || f.ripVLAN1ReceiveVersion != "" || len(f.ripVLAN1OptionLines) > 0 {
			lines = append(lines, "interface Vlan1")
			if f.ripVLAN1SendVersion != "" {
				lines = append(lines, " ip rip send version "+f.ripVLAN1SendVersion)
			}
			if f.ripVLAN1ReceiveVersion != "" {
				lines = append(lines, " ip rip receive version "+f.ripVLAN1ReceiveVersion)
			}
			for _, option := range f.ripVLAN1OptionLines {
				lines = append(lines, " "+option)
			}
			lines = append(lines, "!")
		}
		for name, rules := range f.acls {
			lines = append(lines, "ip access-list extended "+name)
			for _, rule := range rules {
				lines = append(lines, " "+rule)
			}
			lines = append(lines, "!")
		}
		if f.dhcpServer {
			lines = append(lines, "service dhcp")
		}
		return strings.Join(append(lines, "end"), "\n") + "\n"
	case command == "show ip dhcp relay information option":
		serverStatus, relayStatus := "disabled", "disabled"
		if f.serverOption82 {
			serverStatus = "enabled"
		}
		if f.relayOption82 {
			relayStatus = "enabled"
		}
		return fmt.Sprintf("ip dhcp server relay information option(i.e. option 82) is %s\n", serverStatus) +
			fmt.Sprintf("ip dhcp relay information option(i.e. option 82) is %s\n", relayStatus)
	case command == "ip dhcp relay information option":
		f.relayOption82 = true
		return ""
	case command == "no ip dhcp relay information option":
		f.relayOption82 = false
		return ""
	case command == "service dhcp":
		f.dhcpServer = true
		return ""
	case command == "no service dhcp":
		f.dhcpServer = false
		return ""
	case strings.HasPrefix(command, "ip dhcp excluded-address "):
		for _, current := range f.exclusions {
			if current == command {
				return "% Duplicate excluded address\n"
			}
		}
		f.exclusions = append(f.exclusions, command)
		return ""
	case strings.HasPrefix(command, "no ip dhcp excluded-address "):
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.exclusions {
			if current == wanted {
				f.exclusions = append(f.exclusions[:i], f.exclusions[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "ip route "):
		for _, current := range f.routes {
			if current == command {
				return "% Duplicate route\n"
			}
		}
		f.routes = append(f.routes, command)
		return ""
	case strings.HasPrefix(command, "no ip route "):
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.routes {
			if current == wanted {
				f.routes = append(f.routes[:i], f.routes[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "ip prefix-list "):
		fields := strings.Fields(command)
		if len(fields) == 7 && fields[3] == "seq" {
			sequence, err := strconv.Atoi(fields[4])
			if err != nil {
				return "% Invalid prefix-list sequence\n"
			}
			entry := client.RIPPrefixListEntry{Name: fields[2], Prefix: fields[6], Action: fields[5], Sequence: &sequence}
			if err := entry.Validate(); err != nil {
				return "% Invalid prefix-list entry\n"
			}
			if _, exists := f.prefixListEntries[entry.Name]; exists {
				return "% Prefix list already has an entry\n"
			}
			f.prefixListEntries[entry.Name] = entry.Command()
			return ""
		}
		if (len(fields) != 5 && len(fields) != 7 && len(fields) != 9) || fields[3] != "permit" && fields[3] != "deny" {
			return "% Unsupported prefix-list entry\n"
		}
		entry := client.RIPPrefixListEntry{Name: fields[2], Prefix: fields[4], Action: fields[3]}
		if len(fields) == 7 || len(fields) == 9 {
			length, err := strconv.Atoi(fields[6])
			if err != nil {
				return "% Invalid prefix-list modifier\n"
			}
			switch fields[5] {
			case "ge":
				entry.Ge = &length
			case "le":
				entry.Le = &length
			default:
				return "% Invalid prefix-list modifier\n"
			}
			if len(fields) == 9 {
				if fields[7] != "le" {
					return "% Invalid prefix-list modifier\n"
				}
				leLength, err := strconv.Atoi(fields[8])
				if err != nil {
					return "% Invalid prefix-list modifier\n"
				}
				entry.Le = &leLength
			}
		}
		if err := entry.Validate(); err != nil {
			return "% Invalid prefix-list entry\n"
		}
		if _, exists := f.prefixListEntries[entry.Name]; exists {
			return "% Prefix list already has an entry\n"
		}
		f.prefixListEntries[entry.Name] = strings.Replace(entry.Command(), "ip prefix-list "+entry.Name+" ", "ip prefix-list "+entry.Name+" seq 5 ", 1)
		return ""
	case strings.HasPrefix(command, "no ip prefix-list "):
		fields := strings.Fields(command)
		if (len(fields) != 8 && len(fields) != 10 && len(fields) != 12) || fields[2] != "prefix-list" || fields[4] != "seq" {
			return "% Unsupported prefix-list inverse\n"
		}
		name := fields[3]
		sequence, err := strconv.Atoi(fields[5])
		if err != nil || (sequence != 5 && sequence != 10 && sequence != 20) {
			return "% Unsupported prefix-list sequence\n"
		}
		if fields[6] != "permit" && fields[6] != "deny" {
			return "% Unsupported prefix-list action\n"
		}
		entry := client.RIPPrefixListEntry{Name: name, Prefix: fields[7], Action: fields[6]}
		if sequence != 5 {
			entry.Sequence = &sequence
		}
		if len(fields) == 10 || len(fields) == 12 {
			length, err := strconv.Atoi(fields[9])
			if err != nil {
				return "% Invalid prefix-list inverse modifier\n"
			}
			switch fields[8] {
			case "ge":
				entry.Ge = &length
			case "le":
				entry.Le = &length
			default:
				return "% Invalid prefix-list inverse modifier\n"
			}
			if len(fields) == 12 {
				if fields[10] != "le" {
					return "% Invalid prefix-list inverse modifier\n"
				}
				leLength, err := strconv.Atoi(fields[11])
				if err != nil {
					return "% Invalid prefix-list inverse modifier\n"
				}
				entry.Le = &leLength
			}
		}
		if err := entry.Validate(); err != nil {
			return "% Invalid prefix-list inverse\n"
		}
		want := entry.Command()
		if entry.Sequence == nil {
			want = strings.Replace(want, "ip prefix-list "+entry.Name+" ", "ip prefix-list "+entry.Name+" seq 5 ", 1)
		}
		if current, exists := f.prefixListEntries[name]; exists && current == want {
			delete(f.prefixListEntries, name)
		}
		return ""
	case strings.HasPrefix(command, "key chain "):
		name := strings.TrimPrefix(command, "key chain ")
		if name == "" || strings.Contains(name, " ") {
			return "% Invalid key-chain name\n"
		}
		if _, exists := f.keyChains[name]; !exists {
			f.keyChains[name] = []int{}
		}
		f.activeKeyChain = name
		return ""
	case f.activeKeyChain != "" && strings.HasPrefix(command, "key "):
		keyID, err := strconv.Atoi(strings.TrimPrefix(command, "key "))
		if err != nil || keyID < 0 || keyID > 2147483647 {
			return "% Invalid key ID\n"
		}
		for _, current := range f.keyChains[f.activeKeyChain] {
			if current == keyID {
				return "% Duplicate key ID\n"
			}
		}
		f.keyChains[f.activeKeyChain] = append(f.keyChains[f.activeKeyChain], keyID)
		return ""
	case f.activeKeyChain != "" && strings.HasPrefix(command, "no key "):
		keyID, err := strconv.Atoi(strings.TrimPrefix(command, "no key "))
		if err != nil {
			return "% Invalid key ID\n"
		}
		for i, current := range f.keyChains[f.activeKeyChain] {
			if current == keyID {
				f.keyChains[f.activeKeyChain] = append(f.keyChains[f.activeKeyChain][:i], f.keyChains[f.activeKeyChain][i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "no key chain "):
		name := strings.TrimPrefix(command, "no key chain ")
		delete(f.keyChains, name)
		f.activeKeyChain = ""
		return ""
	case command == "router rip":
		f.ripProcess = true
		f.activeRIP = true
		return ""
	case command == "interface vlan 1":
		f.activeVLAN1 = true
		return ""
	case f.activeVLAN1 && (command == "no ip rip send-packet" || command == "no ip rip receive-packet" || command == "no ip rip split-horizon" || command == "ip rip authentication cisco-compatible" || command == "ip rip authentication mode md5" || command == "ip rip authentication mode text" || strings.HasPrefix(command, "ip rip authentication string ") || strings.HasPrefix(command, "ip rip authentication key-chain ") || strings.HasPrefix(command, "ip rip aggregate-address ")):
		for _, current := range f.ripVLAN1OptionLines {
			if current == command {
				return "% duplicate Vlan1 RIP interface option\n"
			}
		}
		f.ripVLAN1OptionLines = append(f.ripVLAN1OptionLines, command)
		return ""
	case f.activeVLAN1 && command == "no ip rip authentication string":
		for i, current := range f.ripVLAN1OptionLines {
			if strings.HasPrefix(current, "ip rip authentication string ") {
				f.ripVLAN1OptionLines = append(f.ripVLAN1OptionLines[:i], f.ripVLAN1OptionLines[i+1:]...)
				break
			}
		}
		return ""
	case f.activeVLAN1 && command == "no ip rip authentication key-chain":
		for i, current := range f.ripVLAN1OptionLines {
			if strings.HasPrefix(current, "ip rip authentication key-chain ") {
				f.ripVLAN1OptionLines = append(f.ripVLAN1OptionLines[:i], f.ripVLAN1OptionLines[i+1:]...)
				break
			}
		}
		return ""
	case f.activeVLAN1 && (command == "ip rip send-packet" || command == "ip rip receive-packet" || command == "ip rip split-horizon poisoned" || command == "no ip rip authentication cisco-compatible" || command == "no ip rip authentication mode md5" || command == "no ip rip authentication mode text" || strings.HasPrefix(command, "no ip rip aggregate-address ")):
		inverse := map[string]string{
			"ip rip send-packet":                        "no ip rip send-packet",
			"ip rip receive-packet":                     "no ip rip receive-packet",
			"ip rip split-horizon poisoned":             "no ip rip split-horizon",
			"no ip rip authentication cisco-compatible": "ip rip authentication cisco-compatible",
			"no ip rip authentication mode md5":         "ip rip authentication mode md5",
			"no ip rip authentication mode text":        "ip rip authentication mode text",
		}
		wanted, ok := inverse[command]
		if !ok {
			wanted = strings.TrimPrefix(command, "no ")
		}
		for i, current := range f.ripVLAN1OptionLines {
			if current == wanted {
				f.ripVLAN1OptionLines = append(f.ripVLAN1OptionLines[:i], f.ripVLAN1OptionLines[i+1:]...)
				break
			}
		}
		return ""
	case f.activeVLAN1 && strings.HasPrefix(command, "ip rip send version "):
		if f.ripVLAN1SendVersion != "" {
			return "% duplicate Vlan1 RIP send version\n"
		}
		f.ripVLAN1SendVersion = strings.TrimPrefix(command, "ip rip send version ")
		return ""
	case command == "no ip rip send version" && f.activeVLAN1:
		f.ripVLAN1SendVersion = ""
		return ""
	case f.activeVLAN1 && strings.HasPrefix(command, "ip rip receive version "):
		if f.ripVLAN1ReceiveVersion != "" {
			return "% duplicate Vlan1 RIP receive version\n"
		}
		f.ripVLAN1ReceiveVersion = strings.TrimPrefix(command, "ip rip receive version ")
		return ""
	case command == "no ip rip receive version" && f.activeVLAN1:
		f.ripVLAN1ReceiveVersion = ""
		return ""
	case command == "no router rip":
		f.ripProcess = false
		f.ripNetworks = nil
		f.ripRoutes = nil
		f.ripNeighbors = nil
		f.ripVersion = 0
		f.ripDefaultMetric = 0
		f.ripTimers = nil
		f.ripReceiveBufferSize = nil
		f.ripMaximumPrefix = nil
		f.ripDistance = nil
		f.ripDefaultInformation = false
		f.ripPassiveVLAN1 = false
		f.ripRedistributeConnected = false
		f.ripRedistributeStatic = false
		f.ripRedistributions = nil
		f.ripDistributeLists = nil
		f.ripDistributePrefixLists = nil
		f.ripOffsetLists = nil
		f.activeRIP = false
		return ""
	case command == "radius-server retransmit 2":
		if f.radiusServerRetransmit != nil {
			return "% Duplicate RADIUS server retransmit\n"
		}
		retransmit := 2
		f.radiusServerRetransmit = &retransmit
		return ""
	case command == "no radius-server retransmit":
		if f.radiusServerRetransmit == nil {
			return "% RADIUS server retransmit is not configured\n"
		}
		f.radiusServerRetransmit = nil
		return ""
	case command == "radius-server dead-time 1":
		if f.radiusServerDeadTime != nil {
			return "% Duplicate RADIUS server dead-time\n"
		}
		minutes := 1
		f.radiusServerDeadTime = &minutes
		return ""
	case command == "no radius-server dead-time":
		if f.radiusServerDeadTime == nil {
			return "% RADIUS server dead-time is not configured\n"
		}
		f.radiusServerDeadTime = nil
		return ""
	case command == "radius-server timeout 2":
		if f.radiusServerTimeout != nil {
			return "% Duplicate RADIUS server timeout\n"
		}
		value := 2
		f.radiusServerTimeout = &value
		return ""
	case command == "no radius-server timeout":
		f.radiusServerTimeout = nil
		return ""
	case strings.HasPrefix(command, "radius-server authentication host "):
		for _, current := range f.radiusAuthenticationHosts {
			if current == command {
				return "% Duplicate RADIUS authentication host\n"
			}
		}
		f.radiusAuthenticationHosts = append(f.radiusAuthenticationHosts, command)
		return ""
	case strings.HasPrefix(command, "no radius-server authentication host "):
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.radiusAuthenticationHosts {
			if current == wanted {
				f.radiusAuthenticationHosts = append(f.radiusAuthenticationHosts[:i], f.radiusAuthenticationHosts[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "network ") && f.activeRIP:
		statement := command
		for _, current := range f.ripNetworks {
			if current == statement {
				return "% Duplicate RIP network\n"
			}
		}
		f.ripNetworks = append(f.ripNetworks, statement)
		return ""
	case strings.HasPrefix(command, "no network ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripNetworks {
			if current == wanted {
				f.ripNetworks = append(f.ripNetworks[:i], f.ripNetworks[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "route ") && f.activeRIP:
		for _, current := range f.ripRoutes {
			if current == command {
				return "% Duplicate RIP route\n"
			}
		}
		f.ripRoutes = append(f.ripRoutes, command)
		return ""
	case strings.HasPrefix(command, "no route ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripRoutes {
			if current == wanted {
				f.ripRoutes = append(f.ripRoutes[:i], f.ripRoutes[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "neighbor ") && f.activeRIP:
		for _, current := range f.ripNeighbors {
			if current == command {
				return "% Duplicate RIP neighbor\n"
			}
		}
		f.ripNeighbors = append(f.ripNeighbors, command)
		return ""
	case strings.HasPrefix(command, "no neighbor ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripNeighbors {
			if current == wanted {
				f.ripNeighbors = append(f.ripNeighbors[:i], f.ripNeighbors[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "default-metric ") && f.activeRIP:
		metric, err := strconv.Atoi(strings.TrimPrefix(command, "default-metric "))
		if err != nil || metric < 1 || metric > 16 {
			return "% invalid RIP default metric\n"
		}
		f.ripDefaultMetric = metric
		return ""
	case command == "no default-metric" && f.activeRIP:
		f.ripDefaultMetric = 0
		return ""
	case strings.HasPrefix(command, "timers basic ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 5 {
			return "% invalid RIP basic timers\n"
		}
		values := [3]int{}
		for i := range values {
			value, err := strconv.Atoi(fields[i+2])
			if err != nil {
				return "% invalid RIP basic timers\n"
			}
			values[i] = value
		}
		setting := client.RIPTimers{Update: values[0], Timeout: values[1], Garbage: values[2]}
		if err := setting.Validate(); err != nil || f.ripTimers != nil {
			return "% invalid or duplicate RIP basic timers\n"
		}
		f.ripTimers = &setting
		return ""
	case command == "no timers basic" && f.activeRIP:
		f.ripTimers = nil
		return ""
	case strings.HasPrefix(command, "recv-buffer-size ") && f.activeRIP:
		value, err := strconv.Atoi(strings.TrimPrefix(command, "recv-buffer-size "))
		setting := client.RIPReceiveBufferSize{Bytes: value}
		if err != nil || setting.Validate() != nil || f.ripReceiveBufferSize != nil {
			return "% invalid or duplicate RIP receive-buffer-size\n"
		}
		f.ripReceiveBufferSize = &setting
		return ""
	case command == "no recv-buffer-size" && f.activeRIP:
		f.ripReceiveBufferSize = nil
		return ""
	case strings.HasPrefix(command, "maximum-prefix ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 2 && len(fields) != 3 {
			return "% invalid RIP maximum-prefix\n"
		}
		maximum, maxErr := strconv.Atoi(fields[1])
		warning := 0
		var warningErr error
		if len(fields) == 3 {
			warning, warningErr = strconv.Atoi(fields[2])
		}
		setting := client.RIPMaximumPrefix{Maximum: maximum, WarningPercent: warning}
		if maxErr != nil || warningErr != nil || setting.Validate() != nil || f.ripMaximumPrefix != nil {
			return "% invalid or duplicate RIP maximum-prefix\n"
		}
		f.ripMaximumPrefix = &setting
		return ""
	case command == "no maximum-prefix" && f.activeRIP:
		f.ripMaximumPrefix = nil
		return ""
	case strings.HasPrefix(command, "distance ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 2 && len(fields) != 3 {
			return "% invalid RIP distance\n"
		}
		value, err := strconv.Atoi(fields[1])
		setting := client.RIPDistance{Value: value}
		if len(fields) == 3 {
			setting.SourcePrefix = fields[2]
		}
		if err != nil || setting.Validate() != nil || f.ripDistance != nil {
			return "% invalid or duplicate RIP distance\n"
		}
		f.ripDistance = &setting
		return ""
	case (command == "no distance" || strings.HasPrefix(command, "no distance ")) && f.activeRIP:
		if f.ripDistance != nil && f.ripDistance.SourcePrefix != "" && command != "no distance "+f.ripDistance.SourcePrefix {
			return "% RIP distance inverse mismatch\n"
		}
		if f.ripDistance != nil && f.ripDistance.SourcePrefix == "" && command != "no distance" {
			return "% RIP distance inverse mismatch\n"
		}
		f.ripDistance = nil
		return ""
	case command == "default-information originate" && f.activeRIP:
		if f.ripDefaultInformation {
			return "% duplicate RIP default-information\n"
		}
		f.ripDefaultInformation = true
		return ""
	case command == "no default-information originate" && f.activeRIP:
		f.ripDefaultInformation = false
		return ""
	case command == "version 1" && f.activeRIP:
		f.ripVersion = 1
		return ""
	case strings.HasPrefix(command, "version ") && f.activeRIP:
		return "% unsupported explicit RIP version\n"
	case command == "no version" && f.activeRIP:
		f.ripVersion = 0
		return ""
	case command == "passive-interface vlan 1" && f.activeRIP:
		f.ripPassiveVLAN1 = true
		return ""
	case command == "no passive-interface vlan 1" && f.activeRIP:
		f.ripPassiveVLAN1 = false
		return ""
	case strings.HasPrefix(command, "distribute-list prefix ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 4 && len(fields) != 5 {
			return "% invalid RIP prefix distribute-list\n"
		}
		setting := client.RIPDistributePrefixList{PrefixList: fields[2], Direction: fields[3]}
		if len(fields) == 5 {
			setting.Interface = fields[4]
		}
		if err := setting.Validate(); err != nil {
			return "% invalid RIP prefix distribute-list\n"
		}
		for _, current := range f.ripDistributePrefixLists {
			currentFields := strings.Fields(current)
			if len(currentFields) < 3 || currentFields[0] != "distribute-list" || currentFields[1] != "prefix" || currentFields[2] != setting.PrefixList {
				continue
			}
			currentInterface := ""
			if len(currentFields) == 5 {
				currentInterface = currentFields[4]
			}
			if (len(currentFields) != 4 && len(currentFields) != 5) || (currentFields[3] == setting.Direction && currentInterface == setting.Interface) {
				return "% duplicate or conflicting RIP prefix distribute-list\n"
			}
		}
		f.ripDistributePrefixLists = append(f.ripDistributePrefixLists, command)
		return ""
	case strings.HasPrefix(command, "no distribute-list prefix ") && f.activeRIP:
		fields := strings.Fields(strings.TrimPrefix(command, "no "))
		if len(fields) != 4 && len(fields) != 5 {
			return "% invalid RIP prefix distribute-list inverse\n"
		}
		setting := client.RIPDistributePrefixList{PrefixList: fields[2], Direction: fields[3]}
		if len(fields) == 5 {
			setting.Interface = fields[4]
		}
		if err := setting.Validate(); err != nil {
			return "% invalid RIP prefix distribute-list inverse\n"
		}
		for i, current := range f.ripDistributePrefixLists {
			if current == setting.Command() {
				f.ripDistributePrefixLists = append(f.ripDistributePrefixLists[:i], f.ripDistributePrefixLists[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "distribute-list ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 3 && len(fields) != 4 {
			return "% invalid RIP distribute-list\n"
		}
		setting := client.RIPDistributeList{AccessList: fields[1], Direction: fields[2]}
		if len(fields) == 4 {
			setting.Interface = fields[3]
		}
		if err := setting.Validate(); err != nil {
			return "% invalid RIP distribute-list\n"
		}
		for _, current := range f.ripDistributeLists {
			if current == setting.Command() {
				return "% duplicate or conflicting RIP distribute-list\n"
			}
		}
		f.ripDistributeLists = append(f.ripDistributeLists, command)
		return ""
	case strings.HasPrefix(command, "no distribute-list ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripDistributeLists {
			if current == wanted {
				f.ripDistributeLists = append(f.ripDistributeLists[:i], f.ripDistributeLists[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "offset-list ") && f.activeRIP:
		fields := strings.Fields(command)
		if len(fields) != 4 && len(fields) != 5 {
			return "% invalid RIP offset-list\n"
		}
		metric, err := strconv.Atoi(fields[3])
		setting := client.RIPOffsetList{AccessList: fields[1], Direction: fields[2], Metric: metric}
		if len(fields) == 5 {
			setting.Interface = fields[4]
		}
		if err != nil || setting.Validate() != nil {
			return "% invalid RIP offset-list\n"
		}
		for _, current := range f.ripOffsetLists {
			currentFields := strings.Fields(current)
			currentInterface := ""
			if len(currentFields) == 5 {
				currentInterface = currentFields[4]
			}
			if currentFields[1] == setting.AccessList && currentFields[2] == setting.Direction && currentInterface == setting.Interface {
				return "% duplicate or conflicting RIP offset-list\n"
			}
		}
		f.ripOffsetLists = append(f.ripOffsetLists, command)
		return ""
	case strings.HasPrefix(command, "no offset-list ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripOffsetLists {
			if current == wanted {
				f.ripOffsetLists = append(f.ripOffsetLists[:i], f.ripOffsetLists[i+1:]...)
				break
			}
		}
		return ""
	case command == "redistribute connected" && f.activeRIP:
		f.ripRedistributeConnected = true
		return ""
	case strings.HasPrefix(command, "redistribute connected metric ") && f.activeRIP:
		metric, err := strconv.Atoi(strings.TrimPrefix(command, "redistribute connected metric "))
		if err != nil || metric < 0 || metric > 16 || f.ripRedistributeConnected || f.ripRedistributeConnectedMetric != nil {
			return "% Invalid connected metric redistribution\n"
		}
		f.ripRedistributeConnectedMetric = &metric
		return ""
	case command == "no redistribute connected" && f.activeRIP:
		f.ripRedistributeConnected = false
		f.ripRedistributeConnectedMetric = nil
		return ""
	case command == "redistribute static" && f.activeRIP:
		if f.ripRedistributeStatic || f.ripRedistributeStaticMetric != nil {
			return "% Duplicate static redistribution\n"
		}
		f.ripRedistributeStatic = true
		return ""
	case strings.HasPrefix(command, "redistribute static metric ") && f.activeRIP:
		metric, err := strconv.Atoi(strings.TrimPrefix(command, "redistribute static metric "))
		if err != nil || metric < 0 || metric > 16 || f.ripRedistributeStatic || f.ripRedistributeStaticMetric != nil {
			return "% Invalid static metric redistribution\n"
		}
		f.ripRedistributeStaticMetric = &metric
		return ""
	case command == "no redistribute static" && f.activeRIP:
		f.ripRedistributeStatic = false
		f.ripRedistributeStaticMetric = nil
		return ""
	case strings.HasPrefix(command, "redistribute ") && f.activeRIP:
		if !validFixtureRIPRedistribution(command) {
			return "% invalid RIP redistribution\n"
		}
		for _, current := range f.ripRedistributions {
			if current == command {
				return "% duplicate RIP redistribution\n"
			}
		}
		f.ripRedistributions = append(f.ripRedistributions, command)
		return ""
	case strings.HasPrefix(command, "no redistribute ") && f.activeRIP:
		wanted := strings.TrimPrefix(command, "no ")
		for i, current := range f.ripRedistributions {
			if current == wanted || strings.HasPrefix(current, wanted+" ") {
				f.ripRedistributions = append(f.ripRedistributions[:i], f.ripRedistributions[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "router ospf "):
		process, err := strconv.ParseUint(strings.TrimPrefix(command, "router ospf "), 10, 16)
		if err != nil || process == 0 {
			return "% invalid OSPF process\n"
		}
		f.activeOSPF = uint16(process)
		return ""
	case strings.HasPrefix(command, "network ") && f.activeOSPF != 0:
		parts := strings.Fields(strings.TrimPrefix(command, "network "))
		if len(parts) != 3 || parts[1] != "area" {
			return "% invalid OSPF network\n"
		}
		key := fmt.Sprintf("%d|%s", f.activeOSPF, parts[0])
		f.ospfNetworks[key] = parts[2]
		return ""
	case strings.HasPrefix(command, "no network ") && f.activeOSPF != 0:
		key := fmt.Sprintf("%d|%s", f.activeOSPF, strings.TrimPrefix(command, "no network "))
		delete(f.ospfNetworks, key)
		return ""
	case strings.HasPrefix(command, "ip access-list extended "):
		name := strings.TrimPrefix(command, "ip access-list extended ")
		if _, exists := f.acls[name]; !exists {
			f.acls[name] = []string{}
		}
		f.activeACL = name
		return ""
	case strings.HasPrefix(command, "no ip access-list extended "):
		name := strings.TrimPrefix(command, "no ip access-list extended ")
		delete(f.acls, name)
		return ""
	case (command == "permit ip any any" || command == "deny ip any any") && f.activeACL != "":
		f.acls[f.activeACL] = append(f.acls[f.activeACL], command)
		return ""
	case commandHasIPv4PrefixPermit(command) && f.activeACL != "":
		f.acls[f.activeACL] = append(f.acls[f.activeACL], command)
		return ""
	case commandHasIPv4AnyDestination25Permit(command) && f.activeACL != "":
		f.acls[f.activeACL] = append(f.acls[f.activeACL], command)
		return ""
	case commandHasIPv4TCPDestinationPortPermit(command) && f.activeACL != "":
		f.acls[f.activeACL] = append(f.acls[f.activeACL], command)
		return ""
	case strings.HasPrefix(command, "no permit tcp ") && f.activeACL != "" && commandHasIPv4TCPDestinationPortPermit(strings.TrimPrefix(command, "no ")):
		want := strings.TrimPrefix(command, "no ")
		for i, rule := range f.acls[f.activeACL] {
			if rule == want {
				f.acls[f.activeACL] = append(f.acls[f.activeACL][:i], f.acls[f.activeACL][i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "no permit ip ") && f.activeACL != "":
		wanted := strings.TrimPrefix(command, "no ")
		entries := f.acls[f.activeACL]
		for i, entry := range entries {
			if entry == wanted {
				f.acls[f.activeACL] = append(entries[:i], entries[i+1:]...)
				break
			}
		}
		return ""
	case strings.HasPrefix(command, "interface ethernet 1/0/"):
		port, err := strconv.ParseUint(strings.TrimPrefix(command, "interface ethernet 1/0/"), 10, 16)
		if err != nil || port == 0 {
			return "% invalid interface\n"
		}
		f.activePort = uint16(port)
		return ""
	case strings.HasPrefix(command, "ip access-group ") && strings.HasSuffix(command, " in"):
		name := strings.TrimSuffix(strings.TrimPrefix(command, "ip access-group "), " in")
		if _, exists := f.acls[name]; !exists {
			return "% unknown ACL\n"
		}
		if current := f.aclBindings[f.activePort]; current != "" && current != name {
			return "% interface already has ACL\n"
		}
		f.aclBindings[f.activePort] = name
		return ""
	case strings.HasPrefix(command, "no ip access-group ") && strings.HasSuffix(command, " in"):
		name := strings.TrimSuffix(strings.TrimPrefix(command, "no ip access-group "), " in")
		if f.aclBindings[f.activePort] == name {
			delete(f.aclBindings, f.activePort)
		}
		return ""
	case command == "no switchport mode":
		delete(f.portModes, f.activePort)
		return ""
	case strings.HasPrefix(command, "switchport mode "):
		mode := strings.TrimPrefix(command, "switchport mode ")
		if mode != "access" && mode != "hybrid" && mode != "trunk" {
			return "% invalid mode\n"
		}
		f.portModes[f.activePort] = mode
		return ""
	case strings.HasPrefix(command, "switchport trunk allowed vlan "):
		vlan := strings.TrimPrefix(command, "switchport trunk allowed vlan ")
		valid := false
		if parsed, err := strconv.ParseUint(vlan, 10, 16); err == nil && parsed >= 1 && parsed <= 4094 {
			valid = true
		} else if startText, endText, ok := strings.Cut(vlan, "-"); ok && !strings.Contains(endText, "-") {
			start, startErr := strconv.ParseUint(startText, 10, 16)
			end, endErr := strconv.ParseUint(endText, 10, 16)
			valid = startErr == nil && endErr == nil && start >= 1 && start < end && end <= 4094
		}
		if !valid {
			return "% invalid trunk allowed VLAN\n"
		}
		f.trunkAllowed[f.activePort] = vlan
		return ""
	case command == "no switchport trunk allowed vlan":
		delete(f.trunkAllowed, f.activePort)
		return ""
	case command == "shutdown":
		f.adminDisabled[f.activePort] = true
		return ""
	case command == "no shutdown":
		delete(f.adminDisabled, f.activePort)
		return ""
	case strings.HasPrefix(command, "description "):
		f.portDescriptions[f.activePort] = strings.TrimPrefix(command, "description ")
		return ""
	case command == "no description":
		delete(f.portDescriptions, f.activePort)
		return ""
	case strings.HasPrefix(command, "switchport access vlan "):
		vlan, err := strconv.ParseUint(strings.TrimPrefix(command, "switchport access vlan "), 10, 16)
		if err != nil || vlan < 1 || vlan > 4094 {
			return "% invalid access VLAN\n"
		}
		f.accessVLANs[f.activePort] = uint16(vlan)
		return ""
	case command == "no switchport access vlan":
		delete(f.accessVLANs, f.activePort)
		return ""
	default:
		return "% unsupported command\n"
	}
}

func validFixtureRIPRedistribution(command string) bool {
	fields := strings.Fields(command)
	if len(fields) == 2 {
		return fields[0] == "redistribute" && (fields[1] == "bgp" || fields[1] == "kernel" || fields[1] == "isis")
	}
	if len(fields) == 4 && fields[0] == "redistribute" && fields[2] == "metric" {
		metric, err := strconv.Atoi(fields[3])
		return err == nil && metric >= 0 && metric <= 16 && (fields[1] == "bgp" || fields[1] == "kernel" || fields[1] == "isis")
	}
	if len(fields) != 3 && len(fields) != 5 || fields[0] != "redistribute" || fields[1] != "ospf" {
		return false
	}
	processID, err := strconv.Atoi(fields[2])
	if err != nil || processID < 1 || processID > 65535 {
		return false
	}
	if len(fields) == 3 {
		return true
	}
	metric, err := strconv.Atoi(fields[4])
	return fields[3] == "metric" && err == nil && metric >= 0 && metric <= 16
}
