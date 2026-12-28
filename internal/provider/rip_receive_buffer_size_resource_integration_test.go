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

func TestRIPReceiveBufferSizeResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newTestRIPReceiveBufferSizeResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripReceiveBufferSizeModel{Bytes: types.Int64Value(8192)}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.ripReceiveBufferSizeSnapshot() == nil || *fixture.ripReceiveBufferSizeSnapshot() != (client.RIPReceiveBufferSize{Bytes: 8192}) {
		t.Fatalf("create diagnostics = %v; receive-buffer size = %+v", createResp.Diagnostics, fixture.ripReceiveBufferSizeSnapshot())
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripReceiveBufferSizeSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; receive-buffer size = %+v", deleteResp.Diagnostics, fixture.ripReceiveBufferSizeSnapshot())
	}
}

func TestRIPReceiveBufferSizeResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newTestRIPReceiveBufferSizeResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripReceiveBufferSizeModel{Bytes: types.Int64Value(8192)}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() || fixture.ripReceiveBufferSizeSnapshot() != nil {
		t.Fatalf("create without RIP process diagnostics = %v; receive-buffer size = %+v", resp.Diagnostics, fixture.ripReceiveBufferSizeSnapshot())
	}
}

func TestRIPReceiveBufferSizeResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPReceiveBufferSizeResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "minimum", id: "8192"},
		{name: "maximum", id: "2147483647"},
		{name: "too small", id: "8191", wantErr: true},
		{name: "too large", id: "2147483648", wantErr: true},
		{name: "not an integer", id: "size", wantErr: true},
		{name: "extra fields", id: "8192|extra", wantErr: true},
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

func newTestRIPReceiveBufferSizeResource(fixture *dhcpExclusionFixture) *ripReceiveBufferSizeResource {
	r := newRIPReceiveBufferSizeResource()
	r.client = newRIPTestClient(fixture)
	return r
}
