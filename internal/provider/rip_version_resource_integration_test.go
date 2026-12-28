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

func TestRIPVersionResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPVersionResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripVersionModel{Version: types.Int64Value(1)}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.ripVersionSnapshot() != 1 {
		t.Fatalf("create diagnostics = %v; version = %d", createResp.Diagnostics, fixture.ripVersionSnapshot())
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripVersionSnapshot() != 0 {
		t.Fatalf("delete diagnostics = %v; version = %d", deleteResp.Diagnostics, fixture.ripVersionSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("version deletion removed the separately managed RIP process")
	}
}

func TestRIPVersionResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPVersionResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripVersionModel{Version: types.Int64Value(1)}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripVersionSnapshot() != 0 {
		t.Fatalf("create without process diagnostics = %v; version = %d", createResp.Diagnostics, fixture.ripVersionSnapshot())
	}
}

func TestRIPVersionResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPVersionResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "version one", id: "1"},
		{name: "default version is not explicit", id: "2", wantErr: true},
		{name: "zero", id: "0", wantErr: true},
		{name: "non-numeric", id: "version", wantErr: true},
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
			var state ripVersionModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Version.ValueInt64() != 1 {
				t.Fatalf("imported version = %d; diagnostics = %v", state.Version.ValueInt64(), resp.Diagnostics)
			}
		})
	}
}
