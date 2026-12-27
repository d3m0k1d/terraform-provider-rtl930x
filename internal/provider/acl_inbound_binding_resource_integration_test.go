//go:build integration

package provider

import (
	"context"
	"testing"
	"time"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
)

func TestACLInboundBindingResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.acls["TF_BINDING_TEST"] = []string{"permit ip any any"}
	fixture.mu.Unlock()
	r := &aclInboundBindingResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &aclInboundBindingModel{
		Port: 5,
		Name: "TF_BINDING_TEST",
	}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.aclBinding(5) != "TF_BINDING_TEST" {
		t.Fatalf("create diagnostics: %v; binding = %q", createResp.Diagnostics, fixture.aclBinding(5))
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() || readResp.State.Raw.IsNull() {
		t.Fatalf("read diagnostics = %v, state = %v", readResp.Diagnostics, readResp.State.Raw)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.aclBinding(5) != "" {
		t.Fatalf("delete diagnostics: %v; binding = %q", deleteResp.Diagnostics, fixture.aclBinding(5))
	}
}
