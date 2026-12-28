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

func TestEthernetPortTrunkAllowedVLANResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.portModes[5] = "trunk"
	fixture.mu.Unlock()
	r := &ethernetPortTrunkAllowedVLANResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &ethernetPortTrunkAllowedVLANModel{Port: 5, VLAN: 2}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.portTrunkAllowed(5) != "2" {
		t.Fatalf("create diagnostics: %v; allowed VLAN = %q", createResp.Diagnostics, fixture.portTrunkAllowed(5))
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.portTrunkAllowed(5) != "" || fixture.portMode(5) != "trunk" {
		t.Fatalf("delete diagnostics: %v; allowed VLAN = %q, mode = %q", deleteResp.Diagnostics, fixture.portTrunkAllowed(5), fixture.portMode(5))
	}
}

func TestEthernetPortTrunkAllowedVLANRangeResourceCRUD(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.portModes[5] = "trunk"
	fixture.mu.Unlock()
	r := &ethernetPortTrunkAllowedVLANRangeResource{client: client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})}
	ctx := context.Background()
	var schemaResp resource.SchemaResponse
	r.Schema(ctx, resource.SchemaRequest{}, &schemaResp)
	plan := tfsdk.Plan{Schema: schemaResp.Schema}
	if diags := plan.Set(ctx, &ethernetPortTrunkAllowedVLANRangeModel{Port: 5, Range: types.StringValue("2-4")}); diags.HasError() {
		t.Fatal(diags)
	}

	createResp := resource.CreateResponse{State: tfsdk.State{Schema: schemaResp.Schema}}
	r.Create(ctx, resource.CreateRequest{Plan: plan}, &createResp)
	if createResp.Diagnostics.HasError() || fixture.portTrunkAllowed(5) != "2-4" {
		t.Fatalf("create diagnostics: %v; allowed VLAN range = %q", createResp.Diagnostics, fixture.portTrunkAllowed(5))
	}

	readResp := resource.ReadResponse{State: createResp.State}
	r.Read(ctx, resource.ReadRequest{State: createResp.State}, &readResp)
	if readResp.Diagnostics.HasError() {
		t.Fatalf("read diagnostics: %v", readResp.Diagnostics)
	}

	deleteResp := resource.DeleteResponse{}
	r.Delete(ctx, resource.DeleteRequest{State: readResp.State}, &deleteResp)
	if deleteResp.Diagnostics.HasError() || fixture.portTrunkAllowed(5) != "" || fixture.portMode(5) != "trunk" {
		t.Fatalf("delete diagnostics: %v; allowed VLAN range = %q, mode = %q", deleteResp.Diagnostics, fixture.portTrunkAllowed(5), fixture.portMode(5))
	}
}

func TestEthernetPortTrunkAllowedVLANNoneReadback(t *testing.T) {
	fixture := newDHCPExclusionFixture(t)
	fixture.mu.Lock()
	fixture.portModes[5] = "trunk allow-null"
	fixture.mu.Unlock()
	c := client.New(client.Config{
		Host: "127.0.0.1", Port: fixture.port, Username: "test", Timeout: 3 * time.Second,
	})
	if err := c.Connect(); err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer c.Close()
	mode, err := c.Switch().EthernetPortMode(5)
	if err != nil || mode != "trunk" {
		t.Fatalf("EthernetPortMode() = (%q, %v); want (trunk, nil)", mode, err)
	}
	value, explicit, err := c.Switch().EthernetPortTrunkAllowedVLAN(5)
	if err != nil || value != "none" || !explicit {
		t.Fatalf("EthernetPortTrunkAllowedVLAN() = (%q, %t, %v); want (none, true, nil)", value, explicit, err)
	}
}
