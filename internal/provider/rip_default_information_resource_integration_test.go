//go:build integration

package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"testing"
)

func TestRIPDefaultInformationResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripDefaultInformationResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDefaultInformationModel{}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || !fixture.ripDefaultInformation {
		t.Fatalf("create diagnostics = %v; configured = %t", createResp.Diagnostics, fixture.ripDefaultInformation)
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripDefaultInformation {
		t.Fatalf("delete diagnostics = %v; configured = %t", deleteResp.Diagnostics, fixture.ripDefaultInformation)
	}
}

func TestRIPDefaultInformationResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ripDefaultInformationResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDefaultInformationModel{}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripDefaultInformation {
		t.Fatalf("create without process diagnostics = %v; configured = %t", createResp.Diagnostics, fixture.ripDefaultInformation)
	}
}

func TestRIPDefaultInformationResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripDefaultInformationResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		id      string
		wantErr bool
	}{{id: "originate"}, {id: "default", wantErr: true}, {id: "", wantErr: true}} {
		resp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil), Schema: schemaResp.Schema}}
		r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
		if got := resp.Diagnostics.HasError(); got != test.wantErr {
			t.Errorf("ImportState(%q) error = %t, diagnostics = %v", test.id, got, resp.Diagnostics)
		}
	}
}
