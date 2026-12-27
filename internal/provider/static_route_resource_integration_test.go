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

func TestStaticRouteResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &staticRouteResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &staticRouteModel{
		Destination: types.StringValue("192.0.2.0/24"),
		NextHop:     types.StringValue("null0"),
	}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	routes := fixture.routeSnapshot()
	if createResp.Diagnostics.HasError() || len(routes) != 1 || routes[0] != "ip route 192.0.2.0/24 null0" {
		t.Fatalf("create diagnostics: %v; routes: %v", createResp.Diagnostics, routes)
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if routes := fixture.routeSnapshot(); deleteResp.Diagnostics.HasError() || len(routes) != 0 {
		t.Fatalf("delete diagnostics: %v; routes: %v", deleteResp.Diagnostics, routes)
	}
}
