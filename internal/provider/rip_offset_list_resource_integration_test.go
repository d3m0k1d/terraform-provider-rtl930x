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

func TestRIPOffsetListResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name      string
		direction string
		iface     string
	}{
		{name: "in", direction: "in"},
		{name: "out", direction: "out"},
		{name: "in Vlan1", direction: "in", iface: "Vlan1"},
		{name: "out Vlan1", direction: "out", iface: "Vlan1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			enableRIPTestProcess(fixture)
			r := newTestRIPOffsetListResource(fixture)
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			iface := types.StringNull()
			if test.iface != "" {
				iface = types.StringValue(test.iface)
			}
			model := &ripOffsetListModel{
				AccessList: types.StringValue("RIP_FILTER"),
				Direction:  types.StringValue(test.direction),
				Metric:     types.Int64Value(7),
				Interface:  iface,
			}
			if diags := plan.Set(ctx, model); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() {
				t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
			}
			want := "offset-list RIP_FILTER " + test.direction + " 7"
			if test.iface != "" {
				want += " " + test.iface
			}
			if got := fixture.ripOffsetListSnapshot(); len(got) != 1 || got[0] != want {
				t.Fatalf("RIP offset-lists after create = %v, want [%q]", got, want)
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || len(fixture.ripOffsetListSnapshot()) != 0 {
				t.Fatalf("delete diagnostics: %v; RIP offset-lists: %v", deleteResp.Diagnostics, fixture.ripOffsetListSnapshot())
			}
			if !fixture.ripProcessSnapshot() {
				t.Fatal("offset-list deletion removed the separately managed RIP process")
			}
		})
	}
}

func TestRIPOffsetListResourceAllowsBothDirections(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	ctx := context.Background()
	type managedDirection struct {
		resource *ripOffsetListResource
		state    tfsdk.State
	}
	create := func(direction string) managedDirection {
		t.Helper()
		r := newTestRIPOffsetListResource(fixture)
		schemaResp, plan := newRIPTestPlan(t, ctx, r)
		if diags := plan.Set(ctx, &ripOffsetListModel{
			AccessList: types.StringValue("RIP_FILTER"),
			Direction:  types.StringValue(direction),
			Metric:     types.Int64Value(7),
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
	if got := fixture.ripOffsetListSnapshot(); len(got) != 2 || got[0] != "offset-list RIP_FILTER in 7" || got[1] != "offset-list RIP_FILTER out 7" {
		t.Fatalf("both directions after create = %v", got)
	}
	inDelete := resource.DeleteResponse{}
	inbound.resource.Delete(ctx, resource.DeleteRequest{State: inbound.state}, &inDelete)
	if inDelete.Diagnostics.HasError() {
		t.Fatalf("inbound delete diagnostics: %v", inDelete.Diagnostics)
	}
	if got := fixture.ripOffsetListSnapshot(); len(got) != 1 || got[0] != "offset-list RIP_FILTER out 7" {
		t.Fatalf("directions after inbound delete = %v", got)
	}
	outDelete := resource.DeleteResponse{}
	outbound.resource.Delete(ctx, resource.DeleteRequest{State: outbound.state}, &outDelete)
	if outDelete.Diagnostics.HasError() || len(fixture.ripOffsetListSnapshot()) != 0 {
		t.Fatalf("outbound delete diagnostics: %v; statements: %v", outDelete.Diagnostics, fixture.ripOffsetListSnapshot())
	}
}

func TestRIPOffsetListResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newTestRIPOffsetListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripOffsetListModel{
		AccessList: types.StringValue("RIP_FILTER"),
		Direction:  types.StringValue("in"),
		Metric:     types.Int64Value(7),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripProcessSnapshot() {
		t.Fatalf("create without process diagnostics = %v; process exists = %t", createResp.Diagnostics, fixture.ripProcessSnapshot())
	}
}

func TestRIPOffsetListResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.ripOffsetLists = []string{"offset-list RIP_FILTER in 7"}
	fixture.mu.Unlock()
	r := newTestRIPOffsetListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripOffsetListModel{
		AccessList: types.StringValue("RIP_FILTER"),
		Direction:  types.StringValue("in"),
		Metric:     types.Int64Value(7),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("create took over an existing RIP offset-list")
	}
	if got := fixture.ripOffsetListSnapshot(); len(got) != 1 || got[0] != "offset-list RIP_FILTER in 7" {
		t.Fatalf("RIP offset-lists after refused takeover = %v", got)
	}
}

func TestRIPOffsetListResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripOffsetListResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "inbound", id: "RIP_FILTER|in|7"},
		{name: "outbound", id: "RIP_FILTER|out|7"},
		{name: "inbound Vlan1", id: "RIP_FILTER|in|7|Vlan1"},
		{name: "lower boundary", id: "RIP_FILTER|in|0"},
		{name: "upper boundary", id: "RIP_FILTER|out|16"},
		{name: "empty ACL", id: "|in|7", wantErr: true},
		{name: "invalid ACL", id: "bad name|in|7", wantErr: true},
		{name: "reserved prefix", id: "prefix|in|7", wantErr: true},
		{name: "invalid direction", id: "RIP_FILTER|both|7", wantErr: true},
		{name: "metric too small", id: "RIP_FILTER|in|-1", wantErr: true},
		{name: "metric too large", id: "RIP_FILTER|out|17", wantErr: true},
		{name: "invalid interface spelling", id: "RIP_FILTER|in|7|vlan1", wantErr: true},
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
			var state ripOffsetListModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			parts := strings.Split(test.id, "|")
			wantInterface := ""
			if len(parts) == 4 {
				wantInterface = parts[3]
			}
			if resp.Diagnostics.HasError() || state.AccessList.ValueString() != "RIP_FILTER" || state.Direction.ValueString() != parts[1] || state.Interface.ValueString() != wantInterface {
				t.Fatalf("imported state = (%q, %q, %d, %q); diagnostics = %v", state.AccessList.ValueString(), state.Direction.ValueString(), state.Metric.ValueInt64(), state.Interface.ValueString(), resp.Diagnostics)
			}
		})
	}
}

func newTestRIPOffsetListResource(fixture *dhcpExclusionFixture) *ripOffsetListResource {
	return &ripOffsetListResource{client: newRIPTestClient(fixture)}
}
