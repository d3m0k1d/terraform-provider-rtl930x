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

func TestRIPRedistributionResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name      string
		source    string
		process   int64
		metric    int64
		hasMetric bool
	}{
		{name: "BGP", source: "bgp"},
		{name: "BGP metric", source: "bgp", metric: 7, hasMetric: true},
		{name: "kernel", source: "kernel"},
		{name: "kernel metric", source: "kernel", metric: 7, hasMetric: true},
		{name: "IS-IS", source: "isis"},
		{name: "IS-IS metric", source: "isis", metric: 7, hasMetric: true},
		{name: "OSPF process", source: "ospf", process: 65000},
		{name: "OSPF metric", source: "ospf", process: 65000, metric: 7, hasMetric: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			enableRIPTestProcess(fixture)
			r := &ripRedistributionResource{client: newRIPTestClient(fixture)}
			ctx := context.Background()
			var schemaResp resource.SchemaResponse
			r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
			processID := types.Int64Null()
			if test.source == "ospf" {
				processID = types.Int64Value(test.process)
			}
			metric := types.Int64Null()
			if test.hasMetric {
				metric = types.Int64Value(test.metric)
			}
			plan := tfsdk.Plan{Schema: schemaResp.Schema}
			if diags := plan.Set(ctx, &ripRedistributionModel{Source: types.StringValue(test.source), ProcessID: processID, Metric: metric}); diags.HasError() {
				t.Fatal(diags)
			}

			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() {
				t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
			}
			setting := client.RIPRedistribution{Source: test.source, ProcessID: int(test.process)}
			if test.hasMetric {
				metricValue := int(test.metric)
				setting.Metric = &metricValue
			}
			if got := fixture.ripRedistributionSnapshot(); len(got) != 1 || got[0] != setting.Command() {
				t.Fatalf("configuration after create = %v; want %q", got, setting.Command())
			}

			readResp := resource.ReadResponse{State: createResp.State}
			r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
			if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
				t.Fatalf("read diagnostics = %v; state = %v", readResp.Diagnostics, readResp.State.Raw)
			}

			deleteResp := resource.DeleteResponse{}
			r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
			if deleteResp.Diagnostics.HasError() || len(fixture.ripRedistributionSnapshot()) != 0 {
				t.Fatalf("delete diagnostics = %v; redistributions = %v", deleteResp.Diagnostics, fixture.ripRedistributionSnapshot())
			}
		})
	}
}

func TestRIPRedistributionResourceRequiresProcess(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ripRedistributionResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripRedistributionModel{Source: types.StringValue("bgp"), ProcessID: types.Int64Null(), Metric: types.Int64Null()}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if !createResp.Diagnostics.HasError() || len(fixture.ripRedistributionSnapshot()) != 0 {
		t.Fatalf("create diagnostics = %v; redistributions = %v", createResp.Diagnostics, fixture.ripRedistributionSnapshot())
	}
}

func TestRIPRedistributionResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.ripRedistributions = []string{"redistribute bgp"}
	fixture.mu.Unlock()
	r := &ripRedistributionResource{client: newRIPTestClient(fixture)}
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripRedistributionModel{Source: types.StringValue("bgp"), ProcessID: types.Int64Null(), Metric: types.Int64Null()}); diags.HasError() {
		t.Fatal(diags)
	}
	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	got := fixture.ripRedistributionSnapshot()
	if !createResp.Diagnostics.HasError() || len(got) != 1 || got[0] != "redistribute bgp" {
		t.Fatalf("create diagnostics = %v; existing redistributions = %v", createResp.Diagnostics, got)
	}
}

func TestRIPRedistributionResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripRedistributionResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name       string
		id         string
		wantSource string
		wantPID    int64
		wantMetric int64
		hasMetric  bool
		wantErr    bool
	}{
		{name: "BGP", id: "bgp", wantSource: "bgp"},
		{name: "BGP metric", id: "bgp|metric|7", wantSource: "bgp", wantMetric: 7, hasMetric: true},
		{name: "kernel", id: "kernel", wantSource: "kernel"},
		{name: "kernel metric", id: "kernel|metric|0", wantSource: "kernel", wantMetric: 0, hasMetric: true},
		{name: "IS-IS", id: "isis", wantSource: "isis"},
		{name: "IS-IS metric", id: "isis|metric|16", wantSource: "isis", wantMetric: 16, hasMetric: true},
		{name: "OSPF", id: "ospf|65000", wantSource: "ospf", wantPID: 65000},
		{name: "OSPF metric", id: "ospf|65000|metric|7", wantSource: "ospf", wantPID: 65000, wantMetric: 7, hasMetric: true},
		{name: "empty", id: "", wantErr: true},
		{name: "OSPF missing process", id: "ospf", wantErr: true},
		{name: "non-OSPF with process", id: "bgp|1", wantErr: true},
		{name: "extra fields", id: "ospf|1|extra", wantErr: true},
		{name: "invalid process", id: "ospf|0", wantErr: true},
		{name: "unknown source", id: "eigrp", wantErr: true},
		{name: "metric too large", id: "bgp|metric|17", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if gotErr := resp.Diagnostics.HasError(); gotErr != test.wantErr {
				t.Fatalf("ImportState(%q) diagnostics = %v; wantErr %t", test.id, resp.Diagnostics, test.wantErr)
			}
			if test.wantErr {
				return
			}
			var state ripRedistributionModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Source.ValueString() != test.wantSource {
				t.Fatalf("imported source = %q; diagnostics = %v", state.Source.ValueString(), resp.Diagnostics)
			}
			if test.wantPID == 0 && !state.ProcessID.IsNull() {
				t.Fatalf("non-OSPF process_id = %s; want null", state.ProcessID.String())
			}
			if test.wantPID != 0 && state.ProcessID.ValueInt64() != test.wantPID {
				t.Fatalf("imported process_id = %d; want %d", state.ProcessID.ValueInt64(), test.wantPID)
			}
			if test.hasMetric && (state.Metric.IsNull() || state.Metric.ValueInt64() != test.wantMetric) {
				t.Fatalf("imported metric = %s; want %d", state.Metric.String(), test.wantMetric)
			}
			if !test.hasMetric && !state.Metric.IsNull() {
				t.Fatalf("bare import has metric = %s; want null", state.Metric.String())
			}
		})
	}
}
