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

func TestRIPRedistributeSourceResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name   string
		source string
		metric types.Int64
	}{
		{name: "connected", source: "connected", metric: types.Int64Null()},
		{name: "connected metric", source: "connected", metric: types.Int64Value(7)},
		{name: "static", source: "static", metric: types.Int64Null()},
		{name: "static metric", source: "static", metric: types.Int64Value(7)},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			enableRIPTestProcess(fixture)
			r := newTestRIPRedistributeSourceResource(fixture, test.source)
			ctx := context.Background()
			schemaResp := ripRedistributeSourceSchema(t, r, ctx)
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, &ripRedistributeSourceModel{Metric: test.metric}); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() || !fixtureRIPRedistributionConfigured(fixture, test.source, test.metric) {
				t.Fatalf("create diagnostics = %v; %s redistribution does not match metric %s", createResp.Diagnostics, test.source, test.metric.String())
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || fixtureRIPRedistributionConfigured(fixture, test.source, types.Int64Null()) {
				t.Fatalf("delete diagnostics = %v; %s redistribution remains", deleteResp.Diagnostics, test.source)
			}
		})
	}
}

func TestRIPRedistributeSourceResourceRejectsMissingProcessAndTakeover(t *testing.T) {
	for _, source := range []string{"connected", "static"} {
		for _, existing := range []bool{false, true} {
			name := "missing process"
			if existing {
				name = "takeover"
			}
			t.Run(source+"/"+name, func(t *testing.T) {
				fixture := newDHCPExclusionFixture(t)
				fixture.mu.Lock()
				fixture.ripProcess = existing
				if existing {
					if source == "connected" {
						fixture.ripRedistributeConnected = true
					} else {
						fixture.ripRedistributeStatic = true
					}
				}
				fixture.mu.Unlock()
				r := newTestRIPRedistributeSourceResource(fixture, source)
				ctx := context.Background()
				schemaResp := ripRedistributeSourceSchema(t, r, ctx)
				plan := tfsdk.Plan{Schema: schemaResp.Schema}
				if diags := plan.Set(ctx, &ripRedistributeSourceModel{Metric: types.Int64Null()}); diags.HasError() {
					t.Fatal(diags)
				}
				createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
				r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
				if !createResp.Diagnostics.HasError() || fixtureRIPRedistributionConfigured(fixture, source, types.Int64Null()) != existing {
					t.Fatalf("create diagnostics = %v; existing %s config state changed", createResp.Diagnostics, source)
				}
			})
		}
	}
}

func TestRIPRedistributeSourceResourceImportState(t *testing.T) {
	ctx := context.Background()
	for _, source := range []string{"connected", "static"} {
		t.Run(source, func(t *testing.T) {
			r := newRIPRedistributeSourceResource(source).(*ripRedistributeSourceResource)
			schemaResp := ripRedistributeSourceSchema(t, r, ctx)
			for _, test := range []struct {
				name       string
				id         string
				wantMetric int64
				hasMetric  bool
				wantErr    bool
			}{
				{name: "bare", id: source},
				{name: "metric", id: source + "|metric|7", wantMetric: 7, hasMetric: true},
				{name: "metric low boundary", id: source + "|metric|0", hasMetric: true},
				{name: "metric high boundary", id: source + "|metric|16", wantMetric: 16, hasMetric: true},
				{name: "metric too large", id: source + "|metric|17", wantErr: true},
				{name: "empty", id: "", wantErr: true},
				{name: "other source", id: otherRIPRedistributionSource(source), wantErr: true},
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
					var state ripRedistributeSourceModel
					resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
					if resp.Diagnostics.HasError() || state.ID.ValueString() != source {
						t.Fatalf("imported ID = %q; diagnostics = %v", state.ID.ValueString(), resp.Diagnostics)
					}
					if test.hasMetric && (state.Metric.IsNull() || state.Metric.ValueInt64() != test.wantMetric) {
						t.Fatalf("imported metric = %s; want %d", state.Metric.String(), test.wantMetric)
					}
					if !test.hasMetric && !state.Metric.IsNull() {
						t.Fatalf("bare import has metric = %s; want null", state.Metric.String())
					}
				})
			}
		})
	}
}

func ripRedistributeSourceSchema(t *testing.T, r *ripRedistributeSourceResource, ctx context.Context) resource.SchemaResponse {
	t.Helper()
	var resp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &resp)
	return resp
}

func newTestRIPRedistributeSourceResource(fixture *dhcpExclusionFixture, source string) *ripRedistributeSourceResource {
	return &ripRedistributeSourceResource{
		client: newRIPTestClient(fixture),
		source: source,
	}
}

func fixtureRIPRedistributionConfigured(fixture *dhcpExclusionFixture, source string, metric types.Int64) bool {
	if metric.IsNull() {
		if source == "connected" {
			return fixture.ripRedistributeConnectedSnapshot()
		}
		return fixture.ripRedistributeStaticSnapshot()
	}
	var actual int
	var configured bool
	if source == "connected" {
		actual, configured = fixture.ripRedistributeConnectedMetricSnapshot()
	} else {
		actual, configured = fixture.ripRedistributeStaticMetricSnapshot()
	}
	return configured && int64(actual) == metric.ValueInt64()
}

func otherRIPRedistributionSource(source string) string {
	if source == "connected" {
		return "static"
	}
	return "connected"
}
