package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

var (
	_ provider.Provider            = &rtl930x{}
	_ provider.ProviderWithActions = &rtl930x{}
)

type rtl930x struct {
	version string
	client  *client.Client
}

func New(version string) func() provider.Provider {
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
	resp.Schema = schema.Schema{
		Attributes: map[string]schema.Attribute{
			"hostname": schema.StringAttribute{
				MarkdownDescription: "Hostname or IP address of the device",
				Required:            true,
			},
			"username": schema.StringAttribute{
				MarkdownDescription: "Username to authenticate with",
				Required:            true,
			},
			"password": schema.StringAttribute{
				MarkdownDescription: "Password to authenticate with",
				Required:            true,
				Sensitive:           true,
			},
		},
	}
}

func (p *rtl930x) Configure(_ context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config struct {
		Hostname string `tfsdk:"hostname"`
		Username string `tfsdk:"username"`
		Password string `tfsdk:"password"`
	}
	if diags := req.Config.Get(context.Background(), &config); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	p.client = client.New(client.Config{
		Host:     config.Hostname,
		Port:     22,
		Username: config.Username,
		Password: config.Password,
	})
	resp.DataSourceData = p
	resp.ResourceData = p
}

func (p *rtl930x) Actions(_ context.Context) []func() action.Action {
	return nil
}

func (p *rtl930x) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{NewVLANResource}
}

func (p *rtl930x) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{NewVLANDataSource}
}
