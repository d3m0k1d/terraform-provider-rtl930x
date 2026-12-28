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

func TestRIPPassiveInterfaceResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPPassiveInterfaceResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripPassiveInterfaceModel{Interface: types.StringValue("Vlan1")}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || !fixture.ripPassiveVLAN1Snapshot() {
		t.Fatalf("create diagnostics = %v; passive = %t", createResp.Diagnostics, fixture.ripPassiveVLAN1Snapshot())
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripPassiveVLAN1Snapshot() {
		t.Fatalf("delete diagnostics = %v; passive = %t", deleteResp.Diagnostics, fixture.ripPassiveVLAN1Snapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("passive-interface deletion removed the separately managed RIP process")
	}
}

func TestRIPPassiveInterfaceResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPPassiveInterfaceResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripPassiveInterfaceModel{Interface: types.StringValue("Vlan1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripPassiveVLAN1Snapshot() {
		t.Fatalf("create without process diagnostics = %v; passive = %t", createResp.Diagnostics, fixture.ripPassiveVLAN1Snapshot())
	}
}

func TestRIPPassiveInterfaceResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.ripPassiveVLAN1 = true
	fixture.mu.Unlock()
	r := newRIPPassiveInterfaceResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripPassiveInterfaceModel{Interface: types.StringValue("Vlan1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || !fixture.ripPassiveVLAN1Snapshot() {
		t.Fatalf("takeover diagnostics = %v; passive = %t", createResp.Diagnostics, fixture.ripPassiveVLAN1Snapshot())
	}
}

func TestRIPPassiveInterfaceResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPPassiveInterfaceResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "Vlan1"},
		{name: "other VLAN not verified", id: "Vlan2", wantErr: true},
		{name: "wrong casing", id: "vlan1", wantErr: true},
		{name: "extra field", id: "Vlan1|other", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if gotErr := resp.Diagnostics.HasError(); gotErr != test.wantErr {
				t.Fatalf("ImportState(%q) diagnostics = %v, wantErr %t", test.id, resp.Diagnostics, test.wantErr)
			}
			if test.wantErr {
				return
			}
			var state ripPassiveInterfaceModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Interface.ValueString() != test.id {
				t.Fatalf("imported interface = %q; diagnostics = %v", state.Interface.ValueString(), resp.Diagnostics)
			}
		})
	}
}
