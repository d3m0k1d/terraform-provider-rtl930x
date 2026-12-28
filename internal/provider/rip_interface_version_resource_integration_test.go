//go:build integration

package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"testing"
)

func TestRIPInterfaceVersionResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name      string
		direction string
		version   string
	}{
		{name: "send version 1", direction: "send", version: "1"},
		{name: "send version 1 compatible", direction: "send", version: "1-compatible"},
		{name: "send version 2", direction: "send", version: "2"},
		{name: "receive version 1", direction: "receive", version: "1"},
		{name: "receive version 2", direction: "receive", version: "2"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			r := &ripInterfaceVersionResource{client: newRIPTestClient(fixture)}
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			if diags := plan.Set(ctx, &ripInterfaceVersionModel{
				Interface: types.StringValue("Vlan1"),
				Direction: types.StringValue(test.direction),
				Version:   types.StringValue(test.version),
			}); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() || fixture.ripVLAN1InterfaceVersionSnapshot(test.direction) != test.version {
				t.Fatalf("create diagnostics = %v; %s version = %q", createResp.Diagnostics, test.direction, fixture.ripVLAN1InterfaceVersionSnapshot(test.direction))
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || fixture.ripVLAN1InterfaceVersionSnapshot(test.direction) != "" {
				t.Fatalf("delete diagnostics = %v; %s version = %q", deleteResp.Diagnostics, test.direction, fixture.ripVLAN1InterfaceVersionSnapshot(test.direction))
			}
		})
	}
}

func TestRIPInterfaceVersionResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripVLAN1SendVersion = "1"
	fixture.mu.Unlock()
	r := &ripInterfaceVersionResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripInterfaceVersionModel{
		Interface: types.StringValue("Vlan1"),
		Direction: types.StringValue("send"),
		Version:   types.StringValue("1"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripVLAN1InterfaceVersionSnapshot("send") != "1" {
		t.Fatalf("takeover diagnostics = %v; send version = %q", createResp.Diagnostics, fixture.ripVLAN1InterfaceVersionSnapshot("send"))
	}
}

func TestRIPInterfaceVersionResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripInterfaceVersionResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name      string
		id        string
		wantError bool
	}{
		{name: "send version 1", id: "Vlan1|send|1"},
		{name: "send version 1 compatible", id: "Vlan1|send|1-compatible"},
		{name: "send version 2", id: "Vlan1|send|2"},
		{name: "receive version 1", id: "Vlan1|receive|1"},
		{name: "receive version 2", id: "Vlan1|receive|2"},
		{name: "other interface", id: "Vlan2|send|1", wantError: true},
		{name: "other direction", id: "Vlan1|both|1", wantError: true},
		{name: "unsupported send version", id: "Vlan1|send|3", wantError: true},
		{name: "unsupported receive compatibility", id: "Vlan1|receive|1-compatible", wantError: true},
		{name: "missing field", id: "Vlan1|send", wantError: true},
		{name: "extra field", id: "Vlan1|send|1|extra", wantError: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if gotError := resp.Diagnostics.HasError(); gotError != test.wantError {
				t.Fatalf("ImportState(%q) diagnostics = %v, wantError %t", test.id, resp.Diagnostics, test.wantError)
			}
			if test.wantError {
				return
			}
			var state ripInterfaceVersionModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Interface.ValueString() != "Vlan1" || state.Direction.ValueString() == "" || state.Version.ValueString() == "" {
				t.Fatalf("imported setting = %#v; diagnostics = %v", state, resp.Diagnostics)
			}
		})
	}
}
