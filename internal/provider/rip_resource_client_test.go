package provider

import (
	"testing"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func TestConfigureRIPResourceClient(t *testing.T) {
	configured := client.New(client.Config{})
	for _, test := range []struct {
		name           string
		providerData   any
		wantClient     *client.Client
		wantConfigured bool
		wantError      bool
	}{
		{name: "nil provider data"},
		{name: "invalid provider data", providerData: struct{}{}, wantError: true},
		{
			name:           "configured provider data",
			providerData:   &rtl930x{client: configured},
			wantClient:     configured,
			wantConfigured: true,
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			resp := &resource.ConfigureResponse{}
			gotClient, gotConfigured := configureRIPResourceClient(test.providerData, resp)
			if gotClient != test.wantClient || gotConfigured != test.wantConfigured {
				t.Fatalf("configureRIPResourceClient() = (%p, %t), want (%p, %t)", gotClient, gotConfigured, test.wantClient, test.wantConfigured)
			}
			if gotError := resp.Diagnostics.HasError(); gotError != test.wantError {
				t.Fatalf("diagnostics has error = %t, want %t", gotError, test.wantError)
			}
		})
	}
}
