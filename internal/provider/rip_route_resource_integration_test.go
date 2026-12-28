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

func TestRIPRouteResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPRouteResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripRouteModel{Prefix: types.StringValue("192.0.2.0/24")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got := fixture.ripRouteSnapshot(); len(got) != 1 || got[0] != "route 192.0.2.0/24" {
		t.Fatalf("RIP route statements after create = %v", got)
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || len(fixture.ripRouteSnapshot()) != 0 {
		t.Fatalf("delete diagnostics = %v; RIP routes = %v", deleteResp.Diagnostics, fixture.ripRouteSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("route deletion removed the separately managed RIP process")
	}
}

func TestRIPRouteResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPRouteResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "192.0.2.0/24"},
		{name: "noncanonical", id: "192.0.2.1/24", wantErr: true},
		{name: "IPv6", id: "2001:db8::/32", wantErr: true},
		{name: "multiple fields", id: "192.0.2.0/24|other", wantErr: true},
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
			var state ripRouteModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Prefix.ValueString() != test.id {
				t.Fatalf("imported state = %q; diagnostics = %v", state.Prefix.ValueString(), resp.Diagnostics)
			}
		})
	}
}
