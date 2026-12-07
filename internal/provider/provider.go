package provider

import (


	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/provider"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
)

var (
	_ provider.Provider            = &rtl930x{}
	_ provider.ProviderWithActions = &rtl930x{}
)

type rtl930x struct {
	version string
}

func New(version string) func () provider.Provider {
	return func() provider.Provider {
		return &rtl930x{
			version: version,
		}
	}
}

func (p *rtl930x) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "rtl930x"
	resp.Version = p.version 

}

func (p *rtl930x) Schema(ctx context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = provider.Schema{
		Attributes: map[string]provider.Attribute{
			"hostname": provider.StringAttribute{
				MarkdownDescription: "Hostname or IP address of the device",
				Required:            true,
			},
			"username": provider.StringAttribute{
				MarkdownDescription: "Username to authenticate with",
				Required:            true,
			},
			"password": provider.StringAttribute{
				MarkdownDescription: "Password to authenticate with",
				Required:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *rtl930x) Configure(_ context.Context, req provider.ConfigureRequest, resp
