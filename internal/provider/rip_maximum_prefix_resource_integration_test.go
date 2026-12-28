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

func TestRIPMaximumPrefixResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripMaximumPrefixResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripMaximumPrefixModel{Maximum: types.Int64Value(1000), WarningPercent: types.Int64Value(80)}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	want := client.RIPMaximumPrefix{Maximum: 1000, WarningPercent: 80}
	if createResp.Diagnostics.HasError() || fixture.ripMaximumPrefixSnapshot() == nil || *fixture.ripMaximumPrefixSnapshot() != want {
		t.Fatalf("create diagnostics = %v; maximum-prefix = %+v", createResp.Diagnostics, fixture.ripMaximumPrefixSnapshot())
	}
	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripMaximumPrefixSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; maximum-prefix = %+v", deleteResp.Diagnostics, fixture.ripMaximumPrefixSnapshot())
	}
}

func TestRIPMaximumPrefixResourceUsesDefaultWarning(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := &ripMaximumPrefixResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripMaximumPrefixModel{Maximum: types.Int64Value(1000), WarningPercent: types.Int64Null()}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	want := client.RIPMaximumPrefix{Maximum: 1000}
	if createResp.Diagnostics.HasError() || fixture.ripMaximumPrefixSnapshot() == nil || *fixture.ripMaximumPrefixSnapshot() != want {
		t.Fatalf("create diagnostics = %v; maximum-prefix = %+v", createResp.Diagnostics, fixture.ripMaximumPrefixSnapshot())
	}
	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: createResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripMaximumPrefixSnapshot() != nil {
		t.Fatalf("delete diagnostics = %v; maximum-prefix = %+v", deleteResp.Diagnostics, fixture.ripMaximumPrefixSnapshot())
	}
}

func TestRIPMaximumPrefixResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ripMaximumPrefixResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	model := ripMaximumPrefixModel{Maximum: types.Int64Value(1000), WarningPercent: types.Int64Value(80)}
	if diags := plan.Set(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripMaximumPrefixSnapshot() != nil {
		t.Fatalf("create without process diagnostics = %v; maximum-prefix = %+v", createResp.Diagnostics, fixture.ripMaximumPrefixSnapshot())
	}
}

func TestRIPMaximumPrefixResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripMaximumPrefixResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name          string
		id            string
		wantWarning   int64
		warningIsNull bool
		wantErr       bool
	}{
		{name: "valid with warning", id: "1000|80", wantWarning: 80},
		{name: "firmware default warning", id: "1000", warningIsNull: true},
		{name: "minimum", id: "1|1", wantWarning: 1},
		{name: "maximum", id: "65535|100", wantWarning: 100},
		{name: "maximum too small", id: "0|80", wantErr: true},
		{name: "maximum too large", id: "65536|80", wantErr: true},
		{name: "warning too large", id: "1000|101", wantErr: true},
		{name: "wrong shape", id: "1000|80|extra", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{Raw: tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil), Schema: schemaResp.Schema}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if got := resp.Diagnostics.HasError(); got != test.wantErr {
				t.Fatalf("ImportState(%q) error = %t, diagnostics = %v", test.id, got, resp.Diagnostics)
			}
			if test.wantErr {
				return
			}
			var imported ripMaximumPrefixModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &imported)...)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read imported state: %v", resp.Diagnostics)
			}
			if test.warningIsNull {
				if !imported.WarningPercent.IsNull() {
					t.Fatalf("imported warning_percent = %s, want null", imported.WarningPercent)
				}
				return
			}
			if imported.WarningPercent.IsNull() || imported.WarningPercent.ValueInt64() != test.wantWarning {
				t.Fatalf("imported warning_percent = %s, want %d", imported.WarningPercent, test.wantWarning)
			}
		})
	}
}
