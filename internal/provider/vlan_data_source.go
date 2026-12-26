package provider

import (
	"context"
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ datasource.DataSource = &vlanDataSource{}

type vlanDataSource struct{ client *client.Client }
type vlanDataSourceModel struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewVLANDataSource() datasource.DataSource { return &vlanDataSource{} }
func (d *vlanDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vlan"
}
func (d *vlanDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{"id": schema.Int64Attribute{Required: true}, "name": schema.StringAttribute{Computed: true}}}
}
func (d *vlanDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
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
func (d *vlanDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var data vlanDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if d.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	if data.ID.IsNull() || data.ID.IsUnknown() || data.ID.ValueInt64() < 1 || data.ID.ValueInt64() > 4094 {
		resp.Diagnostics.AddError("invalid VLAN ID", "VLAN ID must be between 1 and 4094")
		return
	}
	c := d.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	vlans, err := c.Switch().ListVLANs()
	if err != nil {
		resp.Diagnostics.AddError("read VLANs", err.Error())
		return
	}
	for _, vlan := range vlans {
		if int64(vlan.ID) == data.ID.ValueInt64() {
			data.Name = types.StringValue(vlan.Name)
			resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
			return
		}
	}
	resp.Diagnostics.AddError("VLAN not found", "No VLAN exists with the requested ID.")
}
