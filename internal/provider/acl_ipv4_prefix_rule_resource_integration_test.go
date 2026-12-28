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

func TestACLIPv4PrefixRuleResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	r := &aclIPv4PrefixRuleResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	model := &aclIPv4PrefixRuleModel{
		Name: types.StringValue("TEST_PREFIX"), SourcePrefix: types.StringValue("192.0.2.0/24"),
		DestinationPrefix: types.StringValue("198.51.100.0/24"),
	}
	if diags := plan.Set(ctx, model); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	want := []string{"permit ip 192.0.2.0 255.255.255.0 198.51.100.0 255.255.255.0"}
	if createResp.Diagnostics.HasError() || !sameACLRules(fixture.aclSnapshot("TEST_PREFIX"), want) {
		t.Fatalf("create diagnostics: %v; ACL = %v", createResp.Diagnostics, fixture.aclSnapshot("TEST_PREFIX"))
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.aclSnapshot("TEST_PREFIX") != nil {
		t.Fatalf("delete diagnostics: %v; ACL still exists = %t", deleteResp.Diagnostics, fixture.aclSnapshot("TEST_PREFIX") != nil)
	}
}

func sameACLRules(actual, expected []string) bool {
	if len(actual) != len(expected) {
		return false
	}
	for i := range actual {
		if actual[i] != expected[i] {
			return false
		}
	}
	return true
}
