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

func TestRIPNeighborResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPNeighborResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNeighborModel{Address: types.StringValue("192.0.2.1")}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || len(fixture.ripNeighborSnapshot()) != 1 {
		t.Fatalf("create diagnostics = %v; neighbors = %v", createResp.Diagnostics, fixture.ripNeighborSnapshot())
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || len(fixture.ripNeighborSnapshot()) != 0 {
		t.Fatalf("delete diagnostics = %v; neighbors = %v", deleteResp.Diagnostics, fixture.ripNeighborSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("neighbor deletion removed the separately managed RIP process")
	}
}

func TestRIPNeighborResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPNeighborResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNeighborModel{Address: types.StringValue("192.0.2.1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || len(fixture.ripNeighborSnapshot()) != 0 {
		t.Fatalf("create without process diagnostics = %v; neighbors = %v", createResp.Diagnostics, fixture.ripNeighborSnapshot())
	}
}

func TestRIPNeighborResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPNeighborResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "192.0.2.1"},
		{name: "IPv6", id: "2001:db8::1", wantErr: true},
		{name: "noncanonical", id: "192.000.002.001", wantErr: true},
		{name: "multiple fields", id: "192.0.2.1|other", wantErr: true},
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
			var state ripNeighborModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Address.ValueString() != test.id {
				t.Fatalf("imported address = %q; diagnostics = %v", state.Address.ValueString(), resp.Diagnostics)
			}
		})
	}
}
