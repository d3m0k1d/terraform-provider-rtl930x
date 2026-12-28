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

func TestRIPTimersResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripTimersResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripTimersModel{Update: types.Int64Value(31), Timeout: types.Int64Value(181), Garbage: types.Int64Value(121)}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.ripTimersSnapshot() == nil || *fixture.ripTimersSnapshot() != (client.RIPTimers{Update: 31, Timeout: 181, Garbage: 121}) {
		t.Fatalf("create diagnostics = %v; timers = %+v", createResp.Diagnostics, fixture.ripTimersSnapshot())
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripTimersSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; timers = %+v", deleteResp.Diagnostics, fixture.ripTimersSnapshot())
	}
}

func TestRIPTimersResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ripTimersResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripTimersModel{Update: types.Int64Value(31), Timeout: types.Int64Value(181), Garbage: types.Int64Value(121)}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripTimersSnapshot() != nil {
		t.Fatalf("create without process diagnostics = %v; timers = %+v", createResp.Diagnostics, fixture.ripTimersSnapshot())
	}
}

func TestRIPTimersResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripTimersResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "31|181|121"},
		{name: "minimum", id: "5|5|5"},
		{name: "maximum", id: "2147483647|2147483647|2147483647"},
		{name: "too small", id: "4|181|121", wantErr: true},
		{name: "too large", id: "2147483648|181|121", wantErr: true},
		{name: "wrong shape", id: "31|181", wantErr: true},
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
