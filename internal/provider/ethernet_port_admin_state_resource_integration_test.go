//go:build integration

package provider

import (
	"context"
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestEthernetPortAdminStateResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &ethernetPortAdminStateResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &ethernetPortAdminStateModel{Port: 5, Enabled: types.BoolValue(false)}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || !fixture.portIsAdminDisabled(5) {
		t.Fatalf("create diagnostics: %v; disabled = %t", createResp.Diagnostics, fixture.portIsAdminDisabled(5))
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.portIsAdminDisabled(5) {
		t.Fatalf("delete diagnostics: %v; disabled = %t", deleteResp.Diagnostics, fixture.portIsAdminDisabled(5))
	}
}
