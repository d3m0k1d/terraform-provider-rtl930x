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

func TestRIPKeyChainKeyResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newTestRIPKeyChainKeyResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := &ripKeyChainKeyModel{KeyChain: types.StringValue("RIP_KEYS"), KeyID: types.Int64Value(7)}
	if diags := plan.Set(ctx, model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() {
		t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
	}
	if got, exists := fixture.keyChainSnapshot("RIP_KEYS"); !exists || len(got) != 1 || got[0] != 7 {
		t.Fatalf("key-chain fixture after create = (%v, %t), want ([7], true)", got, exists)
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() {
		t.Fatalf("delete diagnostics: %v", deleteResp.Diagnostics)
	}
	if _, exists := fixture.keyChainSnapshot("RIP_KEYS"); exists {
		t.Fatal("dedicated key chain remains after delete")
	}
}

func TestRIPKeyChainKeyResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.keyChains["RIP_KEYS"] = []int{7}
	fixture.mu.Unlock()
	r := newTestRIPKeyChainKeyResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripKeyChainKeyModel{KeyChain: types.StringValue("RIP_KEYS"), KeyID: types.Int64Value(7)}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create took over an existing key chain")
	}
	if got, exists := fixture.keyChainSnapshot("RIP_KEYS"); !exists || len(got) != 1 || got[0] != 7 {
		t.Fatalf("key chain changed after refused takeover = (%v, %t)", got, exists)
	}
}

func TestRIPKeyChainKeyResourceRefusesAdditionalKey(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.keyChains["RIP_KEYS"] = []int{7, 8}
	fixture.mu.Unlock()
	r := newTestRIPKeyChainKeyResource(fixture)
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	state := tfsdk.State{Schema: schemaResp.Schema}
	if diags := state.Set(ctx, &ripKeyChainKeyModel{KeyChain: types.StringValue("RIP_KEYS"), KeyID: types.Int64Value(7)}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.ReadResponse{State: state}
	r.Read(ctx, resource.ReadRequest{State: state}, &resp)
	keys, exists := fixture.keyChainSnapshot("RIP_KEYS")
	if !resp.Diagnostics.HasError() || !exists || len(keys) != 2 {
		t.Fatalf("read diagnostics = %v; fixture keys = %v", resp.Diagnostics, keys)
	}
}

func TestRIPKeyChainKeyResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripKeyChainKeyResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name    string
		id      string
		wantErr bool
	}{
		{name: "valid", id: "RIP_KEYS|7"},
		{name: "minimum", id: "RIP_KEYS|0"},
		{name: "maximum", id: "RIP_KEYS|2147483647"},
		{name: "invalid name", id: "bad name|7", wantErr: true},
		{name: "negative ID", id: "RIP_KEYS|-1", wantErr: true},
		{name: "too large", id: "RIP_KEYS|2147483648", wantErr: true},
		{name: "not numeric", id: "RIP_KEYS|one", wantErr: true},
		{name: "extra fields", id: "RIP_KEYS|7|extra", wantErr: true},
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
			var state ripKeyChainKeyModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.KeyChain.ValueString() != "RIP_KEYS" {
				t.Fatalf("imported key-chain state = %q, diagnostics = %v", state.KeyChain.ValueString(), resp.Diagnostics)
			}
		})
	}
}

func newTestRIPKeyChainKeyResource(fixture *dhcpExclusionFixture) *ripKeyChainKeyResource {
	return &ripKeyChainKeyResource{client: newRIPTestClient(fixture)}
}
