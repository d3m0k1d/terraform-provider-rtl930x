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

func TestRADIUSServerDeadTimeResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &radiusServerDeadTimeResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &radiusServerDeadTimeModel{Minutes: types.Int64Value(1)}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got, present := fixture.radiusServerDeadTimeSnapshot(); !present || got != 1 {
		t.Fatalf("dead-time = %d, present=%t; want 1", got, present)
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("delete diagnostics: %v", deleteResp.Diagnostics)
	}
	if _, present := fixture.radiusServerDeadTimeSnapshot(); present {
		t.Fatal("dead-time remained after delete")
	}
}

func TestRADIUSServerDeadTimeResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &radiusServerDeadTimeResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		id      string
		wantErr bool
	}{{id: "1"}, {id: "2", wantErr: true}, {id: "1|extra", wantErr: true}} {
		resp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil), Schema: schemaResp.Schema}}
		r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
		if resp.Diagnostics.HasError() != test.wantErr {
			t.Fatalf("import %q diagnostics=%v, wantErr=%t", test.id, resp.Diagnostics, test.wantErr)
		}
	}
}
