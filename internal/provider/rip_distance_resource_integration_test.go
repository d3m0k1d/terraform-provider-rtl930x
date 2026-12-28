//go:build integration

package provider

import (
	"context"
	"testing"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRIPDistanceResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripDistanceResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripDistanceModel{Value: types.Int64Value(100), SourcePrefix: types.StringNull()}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.ripDistanceSnapshot() == nil || *fixture.ripDistanceSnapshot() != (client.RIPDistance{Value: 100}) {
		t.Fatalf("create diagnostics = %v; distance = %+v", createResp.Diagnostics, fixture.ripDistanceSnapshot())
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripDistanceSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; distance = %+v", deleteResp.Diagnostics, fixture.ripDistanceSnapshot())
	}
}

func TestRIPDistanceResourceSourcePrefixCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripDistanceResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripDistanceModel{Value: types.Int64Value(100), SourcePrefix: types.StringValue("192.0.2.0/24")}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	want := client.RIPDistance{Value: 100, SourcePrefix: "192.0.2.0/24"}
	if createResp.Diagnostics.HasError() || fixture.ripDistanceSnapshot() == nil || *fixture.ripDistanceSnapshot() != want {
		t.Fatalf("create diagnostics = %v; distance = %+v", createResp.Diagnostics, fixture.ripDistanceSnapshot())
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripDistanceSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; distance = %+v", deleteResp.Diagnostics, fixture.ripDistanceSnapshot())
	}
}

func TestRIPDistanceResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ripDistanceResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDistanceModel{Value: types.Int64Value(100), SourcePrefix: types.StringNull()}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripDistanceSnapshot() != nil {
		t.Fatalf("create without process diagnostics = %v; distance = %+v", createResp.Diagnostics, fixture.ripDistanceSnapshot())
	}
}

func TestRIPDistanceResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripDistanceResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "minimum", id: "1"},
		{name: "normal", id: "100"},
		{name: "maximum", id: "255"},
		{name: "source prefix", id: "100|192.0.2.0/24"},
		{name: "noncanonical source prefix", id: "100|192.0.2.1/24", wantErr: true},
		{name: "wrong shape", id: "100|192.0.2.0/24|extra", wantErr: true},
		{name: "too small", id: "0", wantErr: true},
		{name: "too large", id: "256", wantErr: true},
		{name: "not a number", id: "bad", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil), Schema: schemaResp.Schema}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if got := resp.Diagnostics.HasError(); got != test.wantErr {
				t.Fatalf("ImportState(%q) error = %t, diagnostics = %v", test.id, got, resp.Diagnostics)
			}
		})
	}
}
