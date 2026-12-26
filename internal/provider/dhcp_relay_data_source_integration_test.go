//go:build integration

package provider

import (
	"context"
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestDHCPRelayInformationDataSourceRead(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.relayOption82 = true
	d := &dhcpRelayInformationDataSource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp datasource.SchemaResponse
	d.Schema(ctx, datasource.SchemaRequest{}, &schemaResp)
	resp := datasource.ReadResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	d.Read(ctx, datasource.ReadRequest{}, &resp)
	if resp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", resp.Diagnostics)
	}
	var model dhcpRelayInformationModel
	if diags := resp.State.Get(ctx, &model); diags.HasError() {
		t.Fatal(diags)
	}
	if model.ServerOptionEnabled != types.BoolValue(false) || model.RelayOptionEnabled != types.BoolValue(true) {
		t.Fatalf("status = %+v; want server disabled and relay enabled", model)
	}
}
