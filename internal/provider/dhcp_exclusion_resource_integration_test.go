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
	port             uint16
	mu               sync.Mutex
	exclusions       []string
	routes           []string
	portModes        map[uint16]string
	accessVLANs      map[uint16]uint16
	trunkAllowed     map[uint16]string
	adminDisabled    map[uint16]bool
	portDescriptions map[uint16]string
	activePort       uint16
	ospfNetworks     map[string]string
	activeOSPF       uint16
	acls             map[string][]string
	activeACL        string
	aclBindings      map[uint16]string
	serverOption82   bool
	relayOption82    bool
	dhcpServer       bool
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
	fixture := &dhcpExclusionFixture{port: uint16(listener.Addr().(*net.TCPAddr).Port), portModes: make(map[uint16]string), accessVLANs: make(map[uint16]uint16), trunkAllowed: make(map[uint16]string), adminDisabled: make(map[uint16]bool), portDescriptions: make(map[uint16]string), ospfNetworks: make(map[string]string), acls: make(map[string][]string), aclBindings: make(map[uint16]string)}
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
	case command == "config" || command == "end":
		return ""
	case command == "show running-config":
		lines := append([]string{"!"}, f.exclusions...)
		lines = append(lines, f.routes...)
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
		if _, exists := f.acls[name]; exists {
			return "% duplicate ACL\n"
		}
		f.acls[name] = []string{}
		f.activeACL = name
		return ""
	case strings.HasPrefix(command, "no ip access-list extended "):
		name := strings.TrimPrefix(command, "no ip access-list extended ")
		delete(f.acls, name)
		return ""
	case (command == "permit ip any any" || command == "deny ip any any") && f.activeACL != "":
		f.acls[f.activeACL] = append(f.acls[f.activeACL], command)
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
		if _, err := strconv.ParseUint(vlan, 10, 16); err != nil {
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
