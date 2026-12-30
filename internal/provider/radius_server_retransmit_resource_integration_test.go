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

func TestRADIUSServerRetransmitResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &radiusServerRetransmitResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &radiusServerRetransmitModel{Count: types.Int64Value(2)}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got, present := fixture.radiusServerRetransmitSnapshot(); !present || got != 2 {
		t.Fatalf("retransmit = %d, present=%t; want 2", got, present)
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
	if _, present := fixture.radiusServerRetransmitSnapshot(); present {
		t.Fatal("retransmit remained after delete")
	}
}

func TestRADIUSServerRetransmitResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &radiusServerRetransmitResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		id      string
		wantErr bool
	}{{id: "2"}, {id: "1", wantErr: true}, {id: "2|extra", wantErr: true}} {
		resp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil), Schema: schemaResp.Schema}}
		r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
		if resp.Diagnostics.HasError() != test.wantErr {
			t.Fatalf("import %q diagnostics=%v, wantErr=%t", test.id, resp.Diagnostics, test.wantErr)
		}
	}
}
