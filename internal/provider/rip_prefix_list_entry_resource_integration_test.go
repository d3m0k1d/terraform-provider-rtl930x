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

func TestRIPPrefixListEntryResourceCRUD(t *testing.T) {
	for _, test := range []struct {
		name     string
		action   string
		modifier string
		length   int64
		leLength int64
		sequence int64
		wantLine string
	}{
		{name: "permit", wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24"},
		{name: "deny", action: "deny", wantLine: "ip prefix-list RIP_PREFIX seq 5 deny 192.0.2.0/24"},
		{name: "deny_ge_25", action: "deny", modifier: "ge", length: 25, wantLine: "ip prefix-list RIP_PREFIX seq 5 deny 192.0.2.0/24 ge 25"},
		{name: "deny_le_28", action: "deny", modifier: "le", length: 28, wantLine: "ip prefix-list RIP_PREFIX seq 5 deny 192.0.2.0/24 le 28"},
		{name: "permit_ge_25", action: "permit", modifier: "ge", length: 25, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 25"},
		{name: "permit_ge_26", action: "permit", modifier: "ge", length: 26, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 26"},
		{name: "permit_ge_27", action: "permit", modifier: "ge", length: 27, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 27"},
		{name: "permit_ge_28", action: "permit", modifier: "ge", length: 28, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 28"},
		{name: "permit_ge_29", action: "permit", modifier: "ge", length: 29, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 29"},
		{name: "permit_ge_30", action: "permit", modifier: "ge", length: 30, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 30"},
		{name: "permit_ge_31", action: "permit", modifier: "ge", length: 31, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 31"},
		{name: "permit_ge_32", action: "permit", modifier: "ge", length: 32, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 32"},
		{name: "permit_le_24", action: "permit", modifier: "le", length: 24, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 24"},
		{name: "permit_le_25", action: "permit", modifier: "le", length: 25, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 25"},
		{name: "permit_le_26", action: "permit", modifier: "le", length: 26, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 26"},
		{name: "permit_le_27", action: "permit", modifier: "le", length: 27, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 27"},
		{name: "permit_le_28", action: "permit", modifier: "le", length: 28, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 28"},
		{name: "permit_le_32", action: "permit", modifier: "le", length: 32, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 le 32"},
		{name: "permit_ge_25_le_28", action: "permit", modifier: "ge", length: 25, leLength: 28, wantLine: "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24 ge 25 le 28"},
		{name: "permit_sequence_10", action: "permit", sequence: 10, wantLine: "ip prefix-list RIP_PREFIX seq 10 permit 192.0.2.0/24"},
		{name: "permit_sequence_20", action: "permit", sequence: 20, wantLine: "ip prefix-list RIP_PREFIX seq 20 permit 192.0.2.0/24"},
	} {
		t.Run(test.name, func(t *testing.T) {
			fixture := newDHCPExclusionFixture(t)
			r := newTestRIPPrefixListEntryResource(fixture)
			ctx := context.Background()
			schemaResp, plan := newRIPTestPlan(t, ctx, r)
			model := &ripPrefixListEntryModel{
				Name:   types.StringValue("RIP_PREFIX"),
				Prefix: types.StringValue("192.0.2.0/24"),
			}
			if test.action != "" {
				model.Action = types.StringValue(test.action)
			}
			if test.modifier != "" {
				model.Modifier = types.StringValue(test.modifier)
				model.ModifierLength = types.Int64Value(test.length)
			}
			if test.leLength != 0 {
				model.LeLength = types.Int64Value(test.leLength)
			}
			if test.sequence != 0 {
				model.Sequence = types.Int64Value(test.sequence)
			}
			if diags := plan.Set(ctx, model); diags.HasError() {
				t.Fatal(diags)
			}
			createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
			r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
			if createResp.Diagnostics.HasError() {
				t.Fatalf("create diagnostics: %v", createResp.Diagnostics)
			}
			if got, exists := fixture.prefixListEntrySnapshot("RIP_PREFIX"); !exists || got != test.wantLine {
				t.Fatalf("prefix-list entry after create = %q, exists=%t; want %q", got, exists, test.wantLine)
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
			if _, exists := fixture.prefixListEntrySnapshot("RIP_PREFIX"); exists {
				t.Fatal("prefix-list entry remains after delete")
			}
		})
	}
}

func TestRIPPrefixListEntryResourceRefusesTakeover(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.prefixListEntries["RIP_PREFIX"] = "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24"
	fixture.mu.Unlock()
	r := newTestRIPPrefixListEntryResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripPrefixListEntryModel{
		Name:   types.StringValue("RIP_PREFIX"),
		Prefix: types.StringValue("192.0.2.0/24"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create took over an existing prefix-list entry")
	}
	if got, exists := fixture.prefixListEntrySnapshot("RIP_PREFIX"); !exists || got != "ip prefix-list RIP_PREFIX seq 5 permit 192.0.2.0/24" {
		t.Fatalf("prefix-list entry after rejected takeover = %q, exists=%t", got, exists)
	}
}

func TestRIPPrefixListEntryResourceRefusesUnexpectedEntry(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.prefixListEntries["RIP_PREFIX"] = "ip prefix-list RIP_PREFIX seq 5 deny 192.0.2.0/24"
	fixture.mu.Unlock()
	r := newTestRIPPrefixListEntryResource(fixture)
	ctx := context.Background()
	schemaResp, plan := newRIPTestPlan(t, ctx, r)
	if diags := plan.Set(ctx, &ripPrefixListEntryModel{
		Name:   types.StringValue("RIP_PREFIX"),
		Prefix: types.StringValue("192.0.2.0/24"),
	}); diags.HasError() {
		t.Fatal(diags)
	}
	resp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &resp)
	if !resp.Diagnostics.HasError() {
		t.Fatal("create did not refuse an unexpected prefix-list entry")
	}
}

func TestRIPPrefixListEntryResourceImportState(t *testing.T) {
	ctx := context.Background()
	r := &ripPrefixListEntryResource{}
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	for _, test := range []struct {
		name         string
		id           string
		wantAction   string
		wantModifier string
		wantLength   int64
		wantLeLength int64
		wantSequence int64
		wantErr      bool
	}{
		{name: "permit", id: "RIP_PREFIX|192.0.2.0/24", wantAction: ""},
		{name: "deny", id: "RIP_PREFIX|192.0.2.0/24|deny", wantAction: "deny"},
		{name: "ge minimum", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|25", wantAction: "permit", wantModifier: "ge", wantLength: 25},
		{name: "ge 26", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|26", wantAction: "permit", wantModifier: "ge", wantLength: 26},
		{name: "ge 27", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|27", wantAction: "permit", wantModifier: "ge", wantLength: 27},
		{name: "ge 28", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|28", wantAction: "permit", wantModifier: "ge", wantLength: 28},
		{name: "ge 29", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|29", wantAction: "permit", wantModifier: "ge", wantLength: 29},
		{name: "ge 30", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|30", wantAction: "permit", wantModifier: "ge", wantLength: 30},
		{name: "ge 31", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|31", wantAction: "permit", wantModifier: "ge", wantLength: 31},
		{name: "deny ge 25", id: "RIP_PREFIX|192.0.2.0/24|deny|ge|25", wantAction: "deny", wantModifier: "ge", wantLength: 25},
		{name: "deny le 28", id: "RIP_PREFIX|192.0.2.0/24|deny|le|28", wantAction: "deny", wantModifier: "le", wantLength: 28},
		{name: "ge maximum", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|32", wantAction: "permit", wantModifier: "ge", wantLength: 32},
		{name: "le minimum", id: "RIP_PREFIX|192.0.2.0/24|permit|le|24", wantAction: "permit", wantModifier: "le", wantLength: 24},
		{name: "le 25", id: "RIP_PREFIX|192.0.2.0/24|permit|le|25", wantAction: "permit", wantModifier: "le", wantLength: 25},
		{name: "le 26", id: "RIP_PREFIX|192.0.2.0/24|permit|le|26", wantAction: "permit", wantModifier: "le", wantLength: 26},
		{name: "le 27", id: "RIP_PREFIX|192.0.2.0/24|permit|le|27", wantAction: "permit", wantModifier: "le", wantLength: 27},
		{name: "le middle", id: "RIP_PREFIX|192.0.2.0/24|permit|le|28", wantAction: "permit", wantModifier: "le", wantLength: 28},
		{name: "le maximum", id: "RIP_PREFIX|192.0.2.0/24|permit|le|32", wantAction: "permit", wantModifier: "le", wantLength: 32},
		{name: "combined ge 25 le 28", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|25|le|28", wantAction: "permit", wantModifier: "ge", wantLength: 25, wantLeLength: 28},
		{name: "explicit sequence 10", id: "RIP_PREFIX|192.0.2.0/24|permit|seq|10", wantAction: "permit", wantSequence: 10},
		{name: "explicit sequence 20", id: "RIP_PREFIX|192.0.2.0/24|permit|seq|20", wantAction: "permit", wantSequence: 20},
		{name: "noncanonical", id: "RIP_PREFIX|192.0.2.1/24", wantErr: true},
		{name: "IPv6", id: "RIP_PREFIX|2001:db8::/32", wantErr: true},
		{name: "invalid name", id: "bad name|192.0.2.0/24", wantErr: true},
		{name: "empty prefix", id: "RIP_PREFIX|", wantErr: true},
		{name: "invalid action", id: "RIP_PREFIX|192.0.2.0/24|reject", wantErr: true},
		{name: "unverified deny ge 32", id: "RIP_PREFIX|192.0.2.0/24|deny|ge|32", wantErr: true},
		{name: "unverified deny le 32", id: "RIP_PREFIX|192.0.2.0/24|deny|le|32", wantErr: true},
		{name: "invalid ge lower bound", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|24", wantErr: true},
		{name: "untested ge value", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|33", wantErr: true},
		{name: "invalid le lower bound", id: "RIP_PREFIX|192.0.2.0/24|permit|le|23", wantErr: true},
		{name: "untested le value", id: "RIP_PREFIX|192.0.2.0/24|permit|le|29", wantErr: true},
		{name: "unverified permit prefix", id: "RIP_PREFIX|198.51.100.0/24", wantErr: true},
		{name: "unverified deny prefix", id: "RIP_PREFIX|198.51.100.0/24|deny", wantErr: true},
		{name: "unverified combined qualifiers", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|25|le|32", wantErr: true},
		{name: "modifier missing length", id: "RIP_PREFIX|192.0.2.0/24|permit|ge", wantErr: true},
		{name: "extra fields", id: "RIP_PREFIX|192.0.2.0/24|permit|ge|25|extra", wantErr: true},
		{name: "unverified sequence", id: "RIP_PREFIX|192.0.2.0/24|permit|seq|11", wantErr: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			r.ImportState(ctx, resource.ImportStateRequest{ID: test.id}, &resp)
			if got := resp.Diagnostics.HasError(); got != test.wantErr {
				t.Fatalf("ImportState(%q) diagnostics = %v; wantErr=%t", test.id, resp.Diagnostics, test.wantErr)
			}
			if test.wantErr {
				return
			}
			var state ripPrefixListEntryModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() || state.Name.ValueString() != "RIP_PREFIX" || state.Prefix.ValueString() != "192.0.2.0/24" {
				t.Fatalf("imported identity state = (%q, %q); diagnostics = %v", state.Name.ValueString(), state.Prefix.ValueString(), resp.Diagnostics)
			}
			if test.wantAction != "" && state.Action.ValueString() != test.wantAction {
				t.Fatalf("imported action = %q; want %q", state.Action.ValueString(), test.wantAction)
			}
			if test.wantModifier != "" && (state.Modifier.ValueString() != test.wantModifier || state.ModifierLength.ValueInt64() != test.wantLength) {
				t.Fatalf("imported modifier = (%q, %d); want (%q, %d)", state.Modifier.ValueString(), state.ModifierLength.ValueInt64(), test.wantModifier, test.wantLength)
			}
			if test.wantLeLength != 0 && state.LeLength.ValueInt64() != test.wantLeLength {
				t.Fatalf("imported le_length = %d; want %d", state.LeLength.ValueInt64(), test.wantLeLength)
			}
			if test.wantSequence != 0 && state.Sequence.ValueInt64() != test.wantSequence {
				t.Fatalf("imported sequence = %d; want %d", state.Sequence.ValueInt64(), test.wantSequence)
			}
		})
	}
}

func newTestRIPPrefixListEntryResource(fixture *dhcpExclusionFixture) *ripPrefixListEntryResource {
	return &ripPrefixListEntryResource{client: newRIPTestClient(fixture)}
}
