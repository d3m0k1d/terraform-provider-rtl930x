package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/action"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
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
			"port": schema.Int64Attribute{
				MarkdownDescription: "SSH port on the device. Defaults to 22.",
				Optional:            true,
			},
		},
	}
}

func (p *rtl930x) Configure(_ context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var config struct {
		Hostname string      `tfsdk:"hostname"`
		Username string      `tfsdk:"username"`
		Password string      `tfsdk:"password"`
		Port     types.Int64 `tfsdk:"port"`
	}
	if diags := req.Config.Get(context.Background(), &config); diags.HasError() {
		resp.Diagnostics.Append(diags...)
		return
	}
	port := int64(22)
	if config.Port.IsUnknown() {
		resp.Diagnostics.AddError("invalid SSH port", "The provider port must be known during configuration.")
		return
	}
	if !config.Port.IsNull() {
		port = config.Port.ValueInt64()
	}
	if port < 1 || port > 65535 {
		resp.Diagnostics.AddError("invalid SSH port", "The provider port must be between 1 and 65535.")
		return
	}
	p.client = client.New(client.Config{
		Host:     config.Hostname,
		Port:     uint16(port),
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
	return []func() resource.Resource{NewVLANResource, NewVLANIPv4Resource, NewDHCPPoolResource, NewDHCPExclusionResource, NewDHCPRelayOptionResource, NewDHCPServerResource, NewStaticRouteResource, NewEthernetPortModeResource, NewEthernetPortAccessVLANResource, NewEthernetPortTrunkAllowedVLANResource, NewEthernetPortTrunkAllowedVLANRangeResource, NewEthernetPortAdminStateResource, NewEthernetPortDescriptionResource, NewOSPFNetworkResource, NewRIPProcessResource, NewRIPNetworkResource, NewRIPNetworkInterfaceResource, NewRIPRouteResource, NewRIPDefaultMetricResource, NewRIPVersionResource, NewRIPTimersResource, NewRIPReceiveBufferSizeResource, NewRIPMaximumPrefixResource, NewRIPDistanceResource, NewRIPDefaultInformationResource, NewRIPNeighborResource, NewRIPPassiveInterfaceResource, NewRIPInterfaceVersionResource, NewRIPInterfaceOptionResource, NewRIPDistributeListResource, NewRIPDistributePrefixListResource, NewRIPPrefixListEntryResource, NewRIPOffsetListResource, NewRIPKeyChainKeyResource, NewRIPRedistributeConnectedResource, NewRIPRedistributeStaticResource, NewRIPRedistributionResource, NewRADIUSAuthenticationHostResource, NewRADIUSServerTimeoutResource, NewRADIUSServerRetransmitResource, NewRADIUSServerDeadTimeResource, NewACLIPv4AnyRuleResource, NewACLIPv4PrefixRuleResource, NewACLIPv4AnyDestination25RuleResource, NewACLIPv4TCPDestinationPortRuleResource, NewACLInboundBindingResource}
}

func (p *rtl930x) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{NewVLANDataSource, NewDHCPRelayInformationDataSource}
}
