//go:build integration

package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRIPInterfaceOptionResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name   string
		option client.RIPInterfaceOption
	}{
		{name: "send packets disabled", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionSendPacketDisabled}},
		{name: "receive packets disabled", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionReceivePacketDisabled}},
		{name: "split horizon disabled", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionSplitHorizonDisabled}},
		{name: "cisco-compatible authentication", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionCiscoCompatibleAuth}},
		{name: "MD5 authentication mode", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAuthenticationMD5}},
		{name: "text authentication mode", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAuthenticationText}},
		{name: "authentication string", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAuthenticationString, Value: strings.Repeat("t", 16)}},
		{name: "authentication key-chain binding", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAuthenticationKeyChain, Value: "RIP_KEYS"}},
		{name: "aggregate address", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/24"}},
		{name: "aggregate /25", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/25"}},
		{name: "aggregate /23", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/23"}},
		{name: "aggregate /26", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/26"}},
		{name: "aggregate /30", option: client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionAggregateAddress, Prefix: "192.0.2.0/30"}},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			r := &ripInterfaceOptionResource{client: newRIPTestClient(fixture)}
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			prefix := types.StringNull()
			if test.option.Prefix != "" {
				prefix = types.StringValue(test.option.Prefix)
			}
			value := types.StringNull()
			if test.option.Value != "" {
				value = types.StringValue(test.option.Value)
			}
			if diags := plan.Set(ctx, &ripInterfaceOptionModel{
				Interface: types.StringValue(test.option.Interface),
				Option:    types.StringValue(test.option.Option),
				Prefix:    prefix,
				Value:     value,
			}); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() || !hasRIPVLAN1Option(fixture, test.option.Command()) {
				t.Fatalf("create diagnostics = %v; expected option missing", createResp.Diagnostics)
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v; state missing", readResp.Diagnostics)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || hasRIPVLAN1Option(fixture, test.option.Command()) {
				t.Fatalf("delete diagnostics = %v; option remains", deleteResp.Diagnostics)
			}
		})
	}
}

func TestRIPInterfaceOptionResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	setting := client.RIPInterfaceOption{Interface: "Vlan1", Option: client.RIPInterfaceOptionSendPacketDisabled}
	fixture.mu.Lock()
	fixture.ripVLAN1OptionLines = []string{setting.Command()}
	fixture.mu.Unlock()
	r := &ripInterfaceOptionResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripInterfaceOptionModel{
		Interface: types.StringValue(setting.Interface),
		Option:    types.StringValue(setting.Option),
		Prefix:    types.StringNull(),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || !hasRIPVLAN1Option(fixture, setting.Command()) {
		t.Fatalf("takeover diagnostics = %v; existing option changed", createResp.Diagnostics)
	}
}

func TestRIPInterfaceOptionResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripInterfaceOptionResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name      string
		id        string
		wantError bool
		wantValue string
	}{
		{name: "send packets disabled", id: "Vlan1|send-packet-disabled"},
		{name: "receive packets disabled", id: "Vlan1|receive-packet-disabled"},
		{name: "split horizon disabled", id: "Vlan1|split-horizon-disabled"},
		{name: "cisco-compatible authentication", id: "Vlan1|cisco-compatible-authentication"},
		{name: "MD5 authentication mode", id: "Vlan1|authentication-md5"},
		{name: "text authentication mode", id: "Vlan1|authentication-text"},
		{name: "authentication string", id: "Vlan1|authentication-string|" + strings.Repeat("t", 16), wantValue: strings.Repeat("t", 16)},
		{name: "authentication key-chain binding", id: "Vlan1|authentication-key-chain|RIP_KEYS", wantValue: "RIP_KEYS"},
		{name: "aggregate address", id: "Vlan1|aggregate-address|192.0.2.0/24"},
		{name: "aggregate /25", id: "Vlan1|aggregate-address|192.0.2.0/25"},
		{name: "aggregate /23", id: "Vlan1|aggregate-address|192.0.2.0/23"},
		{name: "aggregate /26", id: "Vlan1|aggregate-address|192.0.2.0/26"},
		{name: "aggregate /30", id: "Vlan1|aggregate-address|192.0.2.0/30"},
		{name: "wrong interface", id: "Vlan2|send-packet-disabled", wantError: true},
		{name: "unsupported option", id: "Vlan1|authentication-key", wantError: true},
		{name: "aggregate missing prefix", id: "Vlan1|aggregate-address", wantError: true},
		{name: "unexpected prefix", id: "Vlan1|send-packet-disabled|192.0.2.0/24", wantError: true},
		{name: "invalid aggregate prefix", id: "Vlan1|aggregate-address|192.0.2.1/24", wantError: true},
		{name: "untested aggregate /29", id: "Vlan1|aggregate-address|192.0.2.0/29", wantError: true},
		{name: "aggregate /32 rejected", id: "Vlan1|aggregate-address|192.0.2.1/32", wantError: true},
		{name: "aggregate /0 rejected", id: "Vlan1|aggregate-address|0.0.0.0/0", wantError: true},
		{name: "extra field", id: "Vlan1|aggregate-address|192.0.2.0/24|extra", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if gotError := resp.Diagnostics.HasError(); gotError != test.wantError {
				t.Fatalf("ImportState(%s) diagnostics = %v, wantError %t", test.name, resp.Diagnostics, test.wantError)
			}
			if test.wantError {
				return
			}
			var state ripInterfaceOptionModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Interface.ValueString() != "Vlan1" || state.Option.ValueString() == "" {
				t.Fatalf("imported setting invalid; diagnostics = %v", resp.Diagnostics)
			}
			if test.wantValue != "" && state.Value.ValueString() != test.wantValue {
				t.Fatal("imported authentication string differs")
			}
			if strings.HasPrefix(test.id, "Vlan1|aggregate-address|") && state.Prefix.ValueString() != strings.TrimPrefix(test.id, "Vlan1|aggregate-address|") {
				t.Fatalf("imported aggregate prefix = %q", state.Prefix.ValueString())
			}
		})
	}
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func hasRIPVLAN1Option(fixture *dhcpExclusionFixture, want string) bool {
	fixture.mu.Lock()
	defer fixture.mu.Unlock()
	return containsString(fixture.ripVLAN1OptionLines, want)
}
