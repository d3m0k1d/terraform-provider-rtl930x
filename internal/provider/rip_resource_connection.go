package provider

import (
	"context"
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func configureRIPResourceClient(providerData any, resp *resource.ConfigureResponse) (*client.Client, bool) {
	if providerData == nil {
		return nil, false
	}
	p, ok := providerData.(*rtl930x)
	if !ok {
		resp.Diagnostics.AddError("invalid provider data", "unexpected provider data type")
		return nil, false
	}
	return p.client, true
}

func connectRIPClient(ctx context.Context, configured *client.Client) (*client.Client, error) {
	if configured == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := configured.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
