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
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"golang.org/x/crypto/ssh"
)

// TestVLANReadStatePreservation exercises the provider through an SSH CLI fixture.
func TestVLANReadStatePreservation(t *testing.T) {
	for _, tc := range []struct {
		name                string
		summary, targeted   string
		wantError, wantNull bool
	}{
		{"incomplete global table preserves state", "Total Existing Vlan:3", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n40 VLAN0040 Static ENET\n", true, false},
		{"summary CLI error preserves state", "% Invalid input", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n", true, false},
		{"targeted VLAN found preserves state", "Total Existing Vlan:1", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n40 VLAN0040 Static ENET\n", true, false},
		{"targeted lookup error preserves state", "Total Existing Vlan:1", "% Invalid input\n", true, false},
		{"confirmed absence removes state", "Total Existing Vlan:1", "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n", false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			port := vlanFixture(t, tc.summary, tc.targeted)
			r := &vlanResource{client: client.New(client.Config{Host: "127.0.0.1", Port: port, Username: "test", Timeout: 3 * time.Second})}
			ctx := context.Background()
			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			state := tfsdk.State{Schema: schemaResp.Schema}
			if diags := state.Set(ctx, &vlanModel{ID: types.Int64Value(40), Name: types.StringValue("VLAN0040")}); diags.HasError() {
				t.Fatal(diags)
			}
			resp := resource.ReadResponse{State: state}
			r.Read(ctx, resource.ReadRequest{State: state}, &resp)
			if resp.Diagnostics.HasError() != tc.wantError {
				t.Fatalf("diagnostics: %v", resp.Diagnostics)
			}
			if resp.State.Raw.IsNull() != tc.wantNull {
				t.Fatalf("state = %v; want null = %v", resp.State.Raw, tc.wantNull)
			}
			if tc.wantError && !resp.State.Raw.Equal(state.Raw) {
				t.Fatalf("state changed after read error: %v", resp.State.Raw)
			}
		})
	}
}

func vlanFixture(t *testing.T, summary, targeted string) uint16 {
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
	t.Cleanup(func() { listener.Close() })
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		server, channels, requests, err := ssh.NewServerConn(conn, config)
		if err != nil {
			return
		}
		defer server.Close()
		go ssh.DiscardRequests(requests)
		ch, ok := <-channels
		if !ok {
			return
		}
		channel, reqs, err := ch.Accept()
		if err != nil {
			return
		}
		defer channel.Close()
		go func() {
			for req := range reqs {
				req.Reply(true, nil)
			}
		}()
		fmt.Fprint(channel, "fixture#")
		scanner := bufio.NewScanner(channel)
		for scanner.Scan() {
			var output string
			switch strings.TrimSpace(scanner.Text()) {
			case "show vlan":
				output = "VLAN Name Type Media Ports\n---- ---- ---- ---- ----\n1 default Static ENET\n"
			case "show vlan summary":
				output = summary + "\n"
			case "show vlan id 40":
				output = targeted
			default:
				output = "% unsupported command\n"
			}
			fmt.Fprintf(channel, "%sfixture#", output)
		}
	}()
	return uint16(listener.Addr().(*net.TCPAddr).Port)
}
