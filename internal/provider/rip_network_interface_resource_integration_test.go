//go:build integration

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRIPNetworkInterfaceResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPNetworkInterfaceResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNetworkInterfaceModel{Interface: types.StringValue("Vlan1")}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got := fixture.ripNetworkSnapshot(); len(got) != 1 || got[0] != "network Vlan1" {
		t.Fatalf("RIP networks after create = %v", got)
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || len(fixture.ripNetworkSnapshot()) != 0 {
		t.Fatalf("delete diagnostics = %v; RIP networks = %v", deleteResp.Diagnostics, fixture.ripNetworkSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("network interface deletion removed the separately managed RIP process")
	}
}

func TestRIPNetworkInterfaceResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPNetworkInterfaceResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNetworkInterfaceModel{Interface: types.StringValue("Vlan1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripProcessSnapshot() {
		t.Fatalf("create without process diagnostics = %v; process exists = %t", createResp.Diagnostics, fixture.ripProcessSnapshot())
	}
}

func TestRIPNetworkInterfaceResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPNetworkInterfaceResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "Vlan1"},
		{name: "lowercase alias", id: "vlan 1", wantErr: true},
		{name: "other interface", id: "Vlan2", wantErr: true},
		{name: "multiple fields", id: "Vlan1|other", wantErr: true},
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
			var state ripNetworkInterfaceModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Interface.ValueString() != test.id {
				t.Fatalf("imported interface = %q; diagnostics = %v", state.Interface.ValueString(), resp.Diagnostics)
			}
		})
	}
}
