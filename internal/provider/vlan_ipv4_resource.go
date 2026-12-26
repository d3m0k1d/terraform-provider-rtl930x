package provider

import (
	"context"
	"fmt"
	"net/netip"
	"strconv"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &vlanIPv4Resource{}
var _ resource.ResourceWithImportState = &vlanIPv4Resource{}

type vlanIPv4Resource struct{ client *client.Client }
type vlanIPv4Model struct {
	VLANID types.Int64  `tfsdk:"vlan_id"`
	CIDR   types.String `tfsdk:"cidr"`
}

func NewVLANIPv4Resource() resource.Resource { return &vlanIPv4Resource{} }

func (r *vlanIPv4Resource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vlan_ipv4"
}

func (r *vlanIPv4Resource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Manages the primary IPv4 address on a VLAN interface. Changing a management address can disconnect the provider.", Attributes: map[string]schema.Attribute{
		"vlan_id": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"cidr":    schema.StringAttribute{Required: true, MarkdownDescription: "IPv4 address and prefix length, for example 192.0.2.1/24."},
	}}
}

func (r *vlanIPv4Resource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *vlanIPv4Resource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id < 1 || id > 4094 {
		resp.Diagnostics.AddError("invalid VLAN ID", "Import ID must be an integer between 1 and 4094.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vlan_id"), id)...)
}

func validVLANIPv4(model vlanIPv4Model) error {
	if model.VLANID.IsNull() || model.VLANID.IsUnknown() || model.VLANID.ValueInt64() < 1 || model.VLANID.ValueInt64() > 4094 {
		return fmt.Errorf("VLAN ID must be between 1 and 4094")
	}
	if model.CIDR.IsNull() || model.CIDR.IsUnknown() {
		return fmt.Errorf("IPv4 CIDR is required")
	}
	cidr := model.CIDR.ValueString()
	p, err := netip.ParsePrefix(cidr)
	if err != nil || !p.Addr().Is4() || p.String() != cidr {
		return fmt.Errorf("CIDR must be a canonical IPv4 address and prefix length")
	}
	return nil
}

func (r *vlanIPv4Resource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vlanIPv4Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validVLANIPv4(plan); err != nil {
		resp.Diagnostics.AddError("invalid VLAN IPv4 configuration", err.Error())
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	id := uint16(plan.VLANID.ValueInt64())
	vlans, err := c.Switch().ListVLANs()
	if err != nil {
		resp.Diagnostics.AddError("read VLANs", err.Error())
		return
	}
	found := false
	for _, vlan := range vlans {
		if vlan.ID == id {
			found = true
			break
		}
	}
	if !found {
		resp.Diagnostics.AddError("VLAN not found", "Create the VLAN before configuring its IPv4 address.")
		return
	}
	current, err := c.Switch().VLANIPv4(id)
	if err != nil {
		resp.Diagnostics.AddError("read VLAN IPv4", err.Error())
		return
	}
	if current != "" {
		resp.Diagnostics.AddError("IPv4 address already configured", "Import the existing address instead of overwriting it.")
		return
	}
	if err := c.Switch().SetVLANIPv4(id, plan.CIDR.ValueString()); err != nil {
		resp.Diagnostics.AddError("configure VLAN IPv4", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vlanIPv4Resource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state vlanIPv4Model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if state.VLANID.IsNull() || state.VLANID.ValueInt64() < 1 || state.VLANID.ValueInt64() > 4094 {
		resp.Diagnostics.AddError("invalid VLAN ID", "State contains an invalid VLAN ID.")
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().VLANIPv4(uint16(state.VLANID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("read VLAN IPv4", err.Error())
		return
	}
	if current == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	state.CIDR = types.StringValue(current)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *vlanIPv4Resource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vlanIPv4Model
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validVLANIPv4(plan); err != nil {
		resp.Diagnostics.AddError("invalid VLAN IPv4 configuration", err.Error())
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	id := uint16(plan.VLANID.ValueInt64())
	current, err := c.Switch().VLANIPv4(id)
	if err != nil {
		resp.Diagnostics.AddError("read VLAN IPv4", err.Error())
		return
	}
	if current != state.CIDR.ValueString() {
		resp.Diagnostics.AddError("VLAN IPv4 changed", "The address changed since refresh; run terraform plan again.")
		return
	}
	if err := c.Switch().SetVLANIPv4(id, plan.CIDR.ValueString()); err != nil {
		resp.Diagnostics.AddError("update VLAN IPv4", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *vlanIPv4Resource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vlanIPv4Model
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := validVLANIPv4(state); err != nil {
		resp.Diagnostics.AddError("invalid VLAN IPv4 state", err.Error())
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	id := uint16(state.VLANID.ValueInt64())
	current, err := c.Switch().VLANIPv4(id)
	if err != nil {
		resp.Diagnostics.AddError("read VLAN IPv4", err.Error())
		return
	}
	if current == "" {
		return
	}
	if current != state.CIDR.ValueString() {
		resp.Diagnostics.AddError("VLAN IPv4 changed", "The address changed since refresh; refusing to remove it.")
		return
	}
	if err := c.Switch().ClearVLANIPv4(id); err != nil {
		resp.Diagnostics.AddError("delete VLAN IPv4", err.Error())
	}
}
