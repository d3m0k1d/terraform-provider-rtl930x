//go:build integration

package provider

import (
	"context"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	"strings"
	"testing"
)

func TestRIPDistributeListResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name      string
		direction string
		iface     string
	}{
		{name: "process inbound", direction: "in"},
		{name: "process outbound", direction: "out"},
		{name: "Vlan1 inbound", direction: "in", iface: "Vlan1"},
		{name: "Vlan1 outbound", direction: "out", iface: "Vlan1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			enableRIPTestProcess(fixture)
			r := newTestRIPDistributeListResource(fixture)
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			model := &ripDistributeListModel{
				AccessList: types.StringValue("RIP_FILTER"),
				Direction:  types.StringValue(test.direction),
			}
			if test.iface != "" {
				model.Interface = types.StringValue(test.iface)
			}
			if diags := plan.Set(ctx, model); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() {
				t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
			}
			want := "distribute-list RIP_FILTER " + test.direction
			if test.iface != "" {
				want += " " + test.iface
			}
			if got := fixture.ripDistributeListSnapshot(); len(got) != 1 || got[0] != want {
				t.Fatalf("RIP distribute-lists after create = %v, want [%q]", got, want)
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || len(fixture.ripDistributeListSnapshot()) != 0 {
				t.Fatalf("delete diagnostics: %v; RIP distribute-lists: %v", deleteResp.Diagnostics, fixture.ripDistributeListSnapshot())
			}
			if !fixture.ripProcessSnapshot() {
				t.Fatal("distribute-list deletion removed the separately managed RIP process")
			}
		})
	}
}

func TestRIPDistributeListResourceAllowsBothDirections(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	ctx := context.Background()
	type managedDirection struct {
		resource *ripDistributeListResource
		state    tfsdk.State
	}
	create := func(direction string) managedDirection {
		t.Helper()
		r := newTestRIPDistributeListResource(fixture)
		schemaResp, plan := newRIPTestPlan(t, ctx, r)
		if diags := plan.Set(ctx, &ripDistributeListModel{
			AccessList: types.StringValue("RIP_FILTER"),
			Direction:  types.StringValue(direction),
		}); diags.HasError() {
			t.Fatal(diags)
		}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("create %s direction diagnostics: %v", direction, resp.Diagnostics)
		}
		return managedDirection{resource: r, state: resp.State}
	}

	inbound := create("in")
	outbound := create("out")
	if got := fixture.ripDistributeListSnapshot(); len(got) != 2 || got[0] != "distribute-list RIP_FILTER in" || got[1] != "distribute-list RIP_FILTER out" {
		t.Fatalf("both directions after create = %v", got)
	}
	inDelete := resource.DeleteResponse{}
	inbound.resource.Delete(ctx, resource.DeleteRequest{State: inbound.state}, &inDelete)
	if inDelete.Diagnostics.HasError() {
		t.Fatalf("inbound delete diagnostics: %v", inDelete.Diagnostics)
	}
	if got := fixture.ripDistributeListSnapshot(); len(got) != 1 || got[0] != "distribute-list RIP_FILTER out" {
		t.Fatalf("directions after inbound delete = %v", got)
	}
	outDelete := resource.DeleteResponse{}
	outbound.resource.Delete(ctx, resource.DeleteRequest{State: outbound.state}, &outDelete)
	if outDelete.Diagnostics.HasError() || len(fixture.ripDistributeListSnapshot()) != 0 {
		t.Fatalf("outbound delete diagnostics: %v; statements: %v", outDelete.Diagnostics, fixture.ripDistributeListSnapshot())
	}
}

func TestRIPDistributeListResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newTestRIPDistributeListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDistributeListModel{
		AccessList: types.StringValue("RIP_FILTER"),
		Direction:  types.StringValue("in"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripProcessSnapshot() {
		t.Fatalf("create without process diagnostics = %v; process exists = %t", createResp.Diagnostics, fixture.ripProcessSnapshot())
	}
}

func TestRIPDistributeListResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.ripDistributeLists = []string{"distribute-list RIP_FILTER in"}
	fixture.mu.Unlock()
	r := newTestRIPDistributeListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDistributeListModel{
		AccessList: types.StringValue("RIP_FILTER"),
		Direction:  types.StringValue("in"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("create took over an existing RIP distribute-list")
	}
	if got := fixture.ripDistributeListSnapshot(); len(got) != 1 || got[0] != "distribute-list RIP_FILTER in" {
		t.Fatalf("RIP distribute-lists after refused takeover = %v", got)
	}
}

func TestRIPDistributeListResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripDistributeListResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "inbound", id: "RIP_FILTER|in"},
		{name: "outbound", id: "RIP_FILTER|out"},
		{name: "Vlan1 inbound", id: "RIP_FILTER|in|Vlan1"},
		{name: "Vlan1 outbound", id: "RIP_FILTER|out|Vlan1"},
		{name: "empty ACL", id: "|in", wantErr: true},
		{name: "invalid ACL", id: "bad name|in", wantErr: true},
		{name: "reserved prefix", id: "prefix|in", wantErr: true},
		{name: "invalid direction", id: "RIP_FILTER|both", wantErr: true},
		{name: "extra fields", id: "RIP_FILTER|in|vlan1", wantErr: true},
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
			var state ripDistributeListModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			parts := strings.Split(test.id, "|")
			wantInterface := ""
			if len(parts) == 3 {
				wantInterface = parts[2]
			}
			if resp.Diagnostics.HasError() || state.AccessList.ValueString() != "RIP_FILTER" || state.Direction.ValueString() != parts[1] || state.Interface.ValueString() != wantInterface {
				t.Fatalf("imported state = (%q, %q, %q); diagnostics = %v", state.AccessList.ValueString(), state.Direction.ValueString(), state.Interface.ValueString(), resp.Diagnostics)
			}
		})
	}
}

func newTestRIPDistributeListResource(fixture *dhcpExclusionFixture) *ripDistributeListResource {
	return &ripDistributeListResource{client: newRIPTestClient(fixture)}
}
