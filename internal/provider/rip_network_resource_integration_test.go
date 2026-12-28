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

func TestRIPNetworkResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPNetworkResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNetworkModel{Prefix: types.StringValue("192.0.2.0/24")}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got := fixture.ripNetworkSnapshot(); len(got) != 1 || got[0] != "network 192.0.2.0/24" {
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
		t.Fatalf("delete diagnostics: %v; RIP networks: %v", deleteResp.Diagnostics, fixture.ripNetworkSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("network deletion removed the separately managed RIP process")
	}
}

func TestRIPNetworkResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPNetworkResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripNetworkModel{Prefix: types.StringValue("192.0.2.0/24")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripProcessSnapshot() {
		t.Fatalf("create without process diagnostics = %v; process exists = %t", createResp.Diagnostics, fixture.ripProcessSnapshot())
	}
}

func TestRIPNetworkResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPNetworkResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "192.0.2.0/24"},
		{name: "host prefix", id: "192.0.2.1/32"},
		{name: "IPv6", id: "2001:db8::/32", wantErr: true},
		{name: "noncanonical", id: "192.0.2.1/24", wantErr: true},
		{name: "multiple fields", id: "192.0.2.0/24|0", wantErr: true},
		{name: "missing prefix length", id: "192.0.2.0", wantErr: true},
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
			var state ripNetworkModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Prefix.ValueString() != test.id {
				t.Fatalf("imported state = %q; diagnostics = %v", state.Prefix.ValueString(), resp.Diagnostics)
			}
		})
	}
}
