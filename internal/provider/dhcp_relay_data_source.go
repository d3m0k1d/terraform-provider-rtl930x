package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &dhcpRelayInformationDataSource{}

type dhcpRelayInformationDataSource struct{ client *client.Client }
type dhcpRelayInformationModel struct {
	ServerOptionEnabled types.Bool `tfsdk:"server_option_enabled"`
	RelayOptionEnabled  types.Bool `tfsdk:"relay_option_enabled"`
}

func NewDHCPRelayInformationDataSource() datasource.DataSource {
	return &dhcpRelayInformationDataSource{}
}

func (d *dhcpRelayInformationDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_relay_information"
}

func (d *dhcpRelayInformationDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Reads the DHCP relay option 82 status. This data source does not change switch configuration.",
		Attributes: map[string]schema.Attribute{
			"server_option_enabled": schema.BoolAttribute{Computed: true},
			"relay_option_enabled":  schema.BoolAttribute{Computed: true},
		},
	}
}

func (d *dhcpRelayInformationDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	p, ok := req.ProviderData.(*rtl930x)
	if !ok {
		resp.Diagnostics.AddError("invalid provider data", "unexpected provider data type")
		return
	}
	d.client = p.client
}

func (d *dhcpRelayInformationDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	c := d.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP relay information", err.Error())
		return
	}
	model := dhcpRelayInformationModel{
		ServerOptionEnabled: types.BoolValue(status.ServerOptionEnabled),
		RelayOptionEnabled:  types.BoolValue(status.RelayOptionEnabled),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}
