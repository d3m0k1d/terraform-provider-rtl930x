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

func TestRIPDefaultMetricResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	enableRIPTestProcess(fixture)
	r := newRIPDefaultMetricResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDefaultMetricModel{Metric: types.Int64Value(7)}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.ripDefaultMetricSnapshot() != 7 {
		t.Fatalf("create diagnostics = %v; metric = %d", createResp.Diagnostics, fixture.ripDefaultMetricSnapshot())
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.ripDefaultMetricSnapshot() != 0 {
		t.Fatalf("delete diagnostics = %v; metric = %d", deleteResp.Diagnostics, fixture.ripDefaultMetricSnapshot())
	}
	if !fixture.ripProcessSnapshot() {
		t.Fatal("default-metric deletion removed the separately managed RIP process")
	}
}

func TestRIPDefaultMetricResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := newRIPDefaultMetricResource()
	r.client = newRIPTestClient(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripDefaultMetricModel{Metric: types.Int64Value(7)}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || fixture.ripDefaultMetricSnapshot() != 0 {
		t.Fatalf("create without process diagnostics = %v; metric = %d", createResp.Diagnostics, fixture.ripDefaultMetricSnapshot())
	}
}

func TestRIPDefaultMetricResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := newRIPDefaultMetricResource()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name       string
		id         string
		wantMetric int64
		wantErr    bool
	}{
		{name: "minimum", id: "1", wantMetric: 1},
		{name: "maximum", id: "16", wantMetric: 16},
		{name: "below range", id: "0", wantErr: true},
		{name: "above range", id: "17", wantErr: true},
		{name: "non-numeric", id: "metric", wantErr: true},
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
			var state ripDefaultMetricModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Metric.ValueInt64() != test.wantMetric {
				t.Fatalf("imported metric = %d; diagnostics = %v", state.Metric.ValueInt64(), resp.Diagnostics)
			}
		})
	}
}
