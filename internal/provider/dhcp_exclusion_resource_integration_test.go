//go:build integration

package provider

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net"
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
	port           uint16
	mu             sync.Mutex
	exclusions     []string
	serverOption82 bool
	relayOption82  bool
	dhcpServer     bool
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
	fixture := &dhcpExclusionFixture{port: uint16(listener.Addr().(*net.TCPAddr).Port)}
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
	default:
		return "% unsupported command\n"
	}
}
