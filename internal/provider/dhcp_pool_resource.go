package provider

import (
	"context"
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type dhcpPoolResource struct{ client *client.Client }
type dhcpPoolModel struct {
	Name    types.String `tfsdk:"name"`
	Network types.String `tfsdk:"network"`
	Router  types.String `tfsdk:"default_router"`
	DNS     types.String `tfsdk:"dns_server"`
}

func NewDHCPPoolResource() resource.Resource { return &dhcpPoolResource{} }
func (r *dhcpPoolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_pool"
}
func (r *dhcpPoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Manages a DHCP pool; does not enable the DHCP server.", Attributes: map[string]schema.Attribute{
		"name":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"network": schema.StringAttribute{Required: true}, "default_router": schema.StringAttribute{Required: true}, "dns_server": schema.StringAttribute{Required: true},
	}}
}
func (r *dhcpPoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	p, ok := req.ProviderData.(*rtl930x)
	if !ok {
		resp.Diagnostics.AddError("invalid provider data", "unexpected provider data type")
		return
	}
	r.client = p.client
}
func (r *dhcpPoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), req.ID)...)
}
func (m dhcpPoolModel) pool() client.DHCPPool {
	return client.DHCPPool{Name: m.Name.ValueString(), Network: m.Network.ValueString(), Router: m.Router.ValueString(), DNS: m.DNS.ValueString()}
}
func (m *dhcpPoolModel) set(p client.DHCPPool) {
	m.Name = types.StringValue(p.Name)
	m.Network = types.StringValue(p.Network)
	m.Router = types.StringValue(p.Router)
	m.DNS = types.StringValue(p.DNS)
}
func (r *dhcpPoolResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *dhcpPoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var m dhcpPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	p := m.pool()
	if err := p.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid DHCP pool", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPPool(p.Name)
	if err != nil {
		resp.Diagnostics.AddError("read DHCP pool", err.Error())
		return
	}
	if current != nil {
		resp.Diagnostics.AddError("DHCP pool exists", "Import the existing pool instead of overwriting it.")
		return
	}
	if err = c.Switch().SetDHCPPool(p); err != nil {
		resp.Diagnostics.AddError("create DHCP pool", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *dhcpPoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var m dhcpPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &m)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	p, err := c.Switch().DHCPPool(m.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("read DHCP pool", err.Error())
		return
	}
	if p == nil {
		resp.State.RemoveResource(ctx)
		return
	}
	m.set(*p)
	resp.Diagnostics.Append(resp.State.Set(ctx, &m)...)
}
func (r *dhcpPoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dhcpPoolModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	p := plan.pool()
	if err := p.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid DHCP pool", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPPool(p.Name)
	if err != nil {
		resp.Diagnostics.AddError("read DHCP pool", err.Error())
		return
	}
	if current == nil || *current != state.pool() {
		resp.Diagnostics.AddError("DHCP pool changed", "The pool changed since refresh; run terraform plan again.")
		return
	}
	if err = c.Switch().SetDHCPPool(p); err != nil {
		resp.Diagnostics.AddError("update DHCP pool", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *dhcpPoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dhcpPoolModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPPool(state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("read DHCP pool", err.Error())
		return
	}
	if current == nil {
		return
	}
	if *current != state.pool() {
		resp.Diagnostics.AddError("DHCP pool changed", "The pool changed since refresh; refusing to remove it.")
		return
	}
	if err = c.Switch().DeleteDHCPPool(current.Name); err != nil {
		resp.Diagnostics.AddError("delete DHCP pool", err.Error())
	}
}
