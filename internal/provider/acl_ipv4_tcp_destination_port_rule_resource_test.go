package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

func TestACLIPv4TCPDestinationPortRuleImportState(t *testing.T) {
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	(&aclIPv4TCPDestinationPortRuleResource{}).Schema(ctx, resource.SchemaRequest{}, &schemaResp)

	tests := []struct {
		name    string
		id      string
		port    int64
		wantErr bool
	}{
		{name: "valid", id: "EDGE|192.0.2.0/24|80", port: 80},
		{name: "port zero", id: "EDGE|192.0.2.0/24|0", port: 0},
		{name: "maximum port", id: "EDGE|192.0.2.0/24|65535", port: 65535},
		{name: "missing port", id: "EDGE|192.0.2.0/24", wantErr: true},
		{name: "extra field", id: "EDGE|192.0.2.0/24|80|extra", wantErr: true},
		{name: "non-numeric port", id: "EDGE|192.0.2.0/24|https", wantErr: true},
		{name: "negative port", id: "EDGE|192.0.2.0/24|-1", wantErr: true},
		{name: "port over maximum", id: "EDGE|192.0.2.0/24|65536", wantErr: true},
		{name: "noncanonical source", id: "EDGE|192.0.2.1/24|80", wantErr: true},
		{name: "invalid ACL name", id: "bad name|192.0.2.0/24|80", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			resp := resource.ImportStateResponse{State: tfsdk.State{
				Raw:    tftypes.NewValue(schemaResp.Schema.Type().TerraformType(ctx), nil),
				Schema: schemaResp.Schema,
			}}
			(&aclIPv4TCPDestinationPortRuleResource{}).ImportState(
				ctx,
				resource.ImportStateRequest{ID: test.id},
				&resp,
			)
			if gotErr := resp.Diagnostics.HasError(); gotErr != test.wantErr {
				t.Fatalf("ImportState(%q) diagnostics = %v, wantErr %t", test.id, resp.Diagnostics, test.wantErr)
			}
			if test.wantErr {
				return
			}

			var state aclIPv4TCPDestinationPortRuleModel
			resp.Diagnostics.Append(resp.State.Get(ctx, &state)...)
			if resp.Diagnostics.HasError() {
				t.Fatalf("read imported state: %v", resp.Diagnostics)
			}
			if state.Name.ValueString() != "EDGE" || state.SourcePrefix.ValueString() != "192.0.2.0/24" || state.DestinationPort.ValueInt64() != test.port {
				t.Fatalf("imported state = (%q, %q, %d), want EDGE, 192.0.2.0/24, %d", state.Name.ValueString(), state.SourcePrefix.ValueString(), state.DestinationPort.ValueInt64(), test.port)
			}
		})
	}
}
