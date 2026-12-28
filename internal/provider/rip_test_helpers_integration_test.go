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

func newRIPTestClient(fixture *dhcpExclusionFixture) *client.Client {
	return client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})
}

func newRIPTestPlan(t *testing.T, ctx context.Context, r resource.Resource) (resource.SchemaResponse, tfsdk.Plan) {
	t.Helper()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	return schemaResp, tfsdk.Plan{Schema: schemaResp.Schema}
}

func enableRIPTestProcess(fixture *dhcpExclusionFixture) {
	fixture.mu.Lock()
	fixture.ripProcess = true
	fixture.mu.Unlock()
}
