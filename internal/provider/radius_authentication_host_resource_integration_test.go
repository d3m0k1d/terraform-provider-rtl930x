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

func TestRADIUSAuthenticationHostResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &radiusAuthenticationHostResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := radiusAuthenticationHostModel{Address: types.StringValue("192.0.2.1")}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got := fixture.radiusAuthenticationHostSnapshot(); len(got) != 1 || got[0] != "radius-server authentication host 192.0.2.1" {
		t.Fatalf("configured RADIUS hosts = %v", got)
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v", readResp.Diagnostics)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || len(fixture.radiusAuthenticationHostSnapshot()) != 0 {
		t.Fatalf("delete diagnostics = %v; hosts = %v", deleteResp.Diagnostics, fixture.radiusAuthenticationHostSnapshot())
	}
}

func TestRADIUSAuthenticationHostResourceDoesNotRequireRIPProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &radiusAuthenticationHostResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &radiusAuthenticationHostModel{Address: types.StringValue("192.0.2.1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || len(fixture.radiusAuthenticationHostSnapshot()) != 1 {
		t.Fatalf("create diagnostics = %v; hosts = %v", createResp.Diagnostics, fixture.radiusAuthenticationHostSnapshot())
	}
}

func TestRADIUSAuthenticationHostResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.radiusAuthenticationHosts = []string{"radius-server authentication host 192.0.2.1"}
	fixture.mu.Unlock()
	r := &radiusAuthenticationHostResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	_, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &radiusAuthenticationHostModel{Address: types.StringValue("192.0.2.1")}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() {
		t.Fatal("create unexpectedly adopted an existing RADIUS host")
	}
	if got := fixture.radiusAuthenticationHostSnapshot(); len(got) != 1 || got[0] != "radius-server authentication host 192.0.2.1" {
		t.Fatalf("existing host changed during refused takeover: %v", got)
	}
}

func TestRADIUSAuthenticationHostResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &radiusAuthenticationHostResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "IPv4", id: "192.0.2.1"},
		{name: "IPv6 is not lifecycle-verified", id: "2001:db8::1", wantErr: true},
		{name: "hostname", id: "radius.example", wantErr: true},
		{name: "noncanonical IPv4", id: "192.000.002.001", wantErr: true},
		{name: "multiple fields", id: "192.0.2.1|key", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if gotErr := resp.Diagnostics.HasError(); gotErr != test.wantErr {
				t.Fatalf("ImportState diagnostics = %v; wantErr=%t", resp.Diagnostics, test.wantErr)
			}
			if test.wantErr {
				return
			}
			var state radiusAuthenticationHostModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Address.ValueString() != test.id {
				t.Fatalf("imported address = %q; diagnostics = %v", state.Address.ValueString(), resp.Diagnostics)
			}
		})
	}
}
