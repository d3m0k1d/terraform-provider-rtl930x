//go:build integration

package provider

import (
	"context"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestRIPDistributePrefixListResourceCRUD(t *testing.T) {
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
			r := newTestRIPDistributePrefixListResource(fixture)
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			model := &ripDistributePrefixListModel{
				PrefixList: types.StringValue("RIP_PREFIX"),
				Direction:  types.StringValue(test.direction),
				Interface:  types.StringNull(),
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
			want := "distribute-list prefix RIP_PREFIX " + test.direction
			if test.iface != "" {
				want += " " + test.iface
			}
			if got := fixture.ripDistributePrefixListSnapshot(); len(got) != 1 || got[0] != want {
				t.Fatalf("RIP prefix-list references after create = %v, want [%q]", got, want)
			}
			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
			}
			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || len(fixture.ripDistributePrefixListSnapshot()) != 0 {
				t.Fatalf("delete diagnostics: %v; RIP prefix-list references: %v", deleteResp.Diagnostics, fixture.ripDistributePrefixListSnapshot())
			}
			if !fixture.ripProcessSnapshot() {
				t.Fatal("prefix-list reference deletion removed the separately managed RIP process")
			}
		})
	}
}

func TestRIPDistributePrefixListResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newTestRIPDistributePrefixListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDistributePrefixListModel{
		PrefixList: types.StringValue("RIP_PREFIX"),
		Direction:  types.StringValue("in"),
		Interface:  types.StringNull(),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() || fixture.ripProcessSnapshot() {
		t.Fatalf("create without process diagnostics = %v; process exists = %t", resp.Diagnostics, fixture.ripProcessSnapshot())
	}
}

func TestRIPDistributePrefixListResourceAllowsBothDirections(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	ctx := context.Background()
	states := make([]tfsdk.State, 0, 4)
	resources := make([]*ripDistributePrefixListResource, 0, 4)
	for _, test := range []struct {
		direction string
		iface     string
	}{
		{direction: "in"},
		{direction: "out"},
		{direction: "in", iface: "Vlan1"},
		{direction: "out", iface: "Vlan1"},
	} {
		r := newTestRIPDistributePrefixListResource(fixture)
		schemaResp, plan := newRIPTestPlan(t, ctx, r)
		iface := types.StringNull()
		if test.iface != "" {
			iface = types.StringValue(test.iface)
		}
		if diags := plan.Set(ctx, &ripDistributePrefixListModel{
			PrefixList: types.StringValue("RIP_PREFIX"),
			Direction:  types.StringValue(test.direction),
			Interface:  iface,
		}); diags.HasError() {
			t.Fatal(diags)
		}
		resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
		r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("create %s %s diagnostics: %v", test.direction, test.iface, resp.Diagnostics)
		}
		states = append(states, resp.State)
		resources = append(resources, r)
	}
	if got := fixture.ripDistributePrefixListSnapshot(); len(got) != 4 {
		t.Fatalf("both directions after create = %v", got)
	}
	for index, test := range []struct {
		direction string
		iface     string
	}{
		{direction: "in"},
		{direction: "out"},
		{direction: "in", iface: "Vlan1"},
		{direction: "out", iface: "Vlan1"},
	} {
		resp := resource.DeleteResponse{}
		resources[index].Delete(ctx, resource.DeleteRequest{State: states[index]}, &resp)
		if resp.Diagnostics.HasError() {
			t.Fatalf("delete %s %s diagnostics: %v", test.direction, test.iface, resp.Diagnostics)
		}
		if got := fixture.ripDistributePrefixListSnapshot(); len(got) != 3-index {
			t.Fatalf("references after deleting %s %s = %v", test.direction, test.iface, got)
		}
	}
}

func TestRIPDistributePrefixListResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.ripDistributePrefixLists = []string{"distribute-list prefix RIP_PREFIX in"}
	fixture.mu.Unlock()
	r := newTestRIPDistributePrefixListResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDistributePrefixListModel{
		PrefixList: types.StringValue("RIP_PREFIX"),
		Direction:  types.StringValue("in"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create took over an existing RIP prefix-list reference")
	}
	if got := fixture.ripDistributePrefixListSnapshot(); len(got) != 1 || got[0] != "distribute-list prefix RIP_PREFIX in" {
		t.Fatalf("RIP prefix-list references after refused takeover = %v", got)
	}
}

func TestRIPDistributePrefixListResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripDistributePrefixListResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "inbound", id: "RIP_PREFIX|in"},
		{name: "outbound", id: "RIP_PREFIX|out"},
		{name: "Vlan1 inbound", id: "RIP_PREFIX|in|Vlan1"},
		{name: "Vlan1 outbound", id: "RIP_PREFIX|out|Vlan1"},
		{name: "empty prefix list", id: "|in", wantErr: true},
		{name: "invalid prefix list", id: "bad name|in", wantErr: true},
		{name: "invalid direction", id: "RIP_PREFIX|both", wantErr: true},
		{name: "extra fields", id: "RIP_PREFIX|in|vlan1", wantErr: true},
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
			var state ripDistributePrefixListModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			parts := strings.Split(test.id, "|")
			wantInterface := ""
			if len(parts) == 3 {
				wantInterface = parts[2]
			}
			if resp.Diagnostics.HasError() || state.PrefixList.ValueString() != "RIP_PREFIX" || state.Direction.ValueString() != parts[1] || state.Interface.ValueString() != wantInterface {
				t.Fatalf("imported state = (%q, %q, %q); diagnostics = %v", state.PrefixList.ValueString(), state.Direction.ValueString(), state.Interface.ValueString(), resp.Diagnostics)
			}
		})
	}
}

func newTestRIPDistributePrefixListResource(fixture *dhcpExclusionFixture) *ripDistributePrefixListResource {
	return &ripDistributePrefixListResource{client: newRIPTestClient(fixture)}
}
