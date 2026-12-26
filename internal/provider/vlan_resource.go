package provider

import (
	"context"
	"strconv"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &vlanResource{}
var _ resource.ResourceWithImportState = &vlanResource{}

type vlanResource struct{ client *client.Client }
type vlanModel struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewVLANResource() resource.Resource { return &vlanResource{} }
func (r *vlanResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil || id < 1 || id > 4094 {
		resp.Diagnostics.AddError("invalid VLAN ID", "Import ID must be an integer between 1 and 4094.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), id)...)
}
func (r *vlanResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vlan"
}
func (r *vlanResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":   schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		"name": schema.StringAttribute{Required: true},
	}}
}
func (r *vlanResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
func (r *vlanResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan vlanModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	if plan.ID.IsNull() || plan.ID.ValueInt64() <= 0 || plan.ID.ValueInt64() > 4094 {
		resp.Diagnostics.AddError("invalid VLAN ID", "VLAN ID must be between 1 and 4094")
		return
	}
	c := r.client.Fork()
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
		if int64(vlan.ID) == plan.ID.ValueInt64() {
			resp.Diagnostics.AddError("VLAN already exists", "Import the existing VLAN instead of creating it.")
			return
		}
	}
	if err := c.Switch().CreateVLAN(client.VLAN{ID: uint16(plan.ID.ValueInt64()), Name: plan.Name.ValueString()}); err != nil {
		resp.Diagnostics.AddError("create VLAN", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *vlanResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	var state vlanModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c := r.client.Fork()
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
		if int64(vlan.ID) == state.ID.ValueInt64() {
			state.Name = types.StringValue(vlan.Name)
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	_, found, err := c.Switch().VLANByID(uint16(state.ID.ValueInt64()))
	if err != nil {
		resp.Diagnostics.AddError("verify VLAN absence", err.Error())
		return
	}
	if found {
		resp.Diagnostics.AddError("inconsistent VLAN output", "The switch's targeted VLAN lookup found this VLAN, but the complete VLAN list did not. State was preserved; run refresh again.")
		return
	}
	resp.State.RemoveResource(ctx)
}
func (r *vlanResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vlanModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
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
	vlans, err := c.Switch().ListVLANs()
	if err != nil {
		resp.Diagnostics.AddError("read VLANs", err.Error())
		return
	}
	found := false
	for _, vlan := range vlans {
		if int64(vlan.ID) == state.ID.ValueInt64() {
			found = true
			if vlan.Name != state.Name.ValueString() {
				resp.Diagnostics.AddError("VLAN changed", "The VLAN changed since refresh; run terraform plan again.")
				return
			}
			break
		}
	}
	if !found {
		resp.Diagnostics.AddError("VLAN changed", "The VLAN was removed since refresh; run terraform plan again.")
		return
	}
	if err := c.Switch().CreateVLAN(client.VLAN{ID: uint16(plan.ID.ValueInt64()), Name: plan.Name.ValueString()}); err != nil {
		resp.Diagnostics.AddError("update VLAN", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *vlanResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state vlanModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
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
	vlans, err := c.Switch().ListVLANs()
	if err != nil {
		resp.Diagnostics.AddError("read VLANs", err.Error())
		return
	}
	found := false
	for _, vlan := range vlans {
		if int64(vlan.ID) == state.ID.ValueInt64() {
			found = true
			if vlan.Name != state.Name.ValueString() {
				resp.Diagnostics.AddError("VLAN changed", "The VLAN changed since refresh; refusing to remove it.")
				return
			}
			break
		}
	}
	if !found {
		return
	}
	if err := c.Switch().DeleteVLAN(uint16(state.ID.ValueInt64())); err != nil {
		resp.Diagnostics.AddError("delete VLAN", err.Error())
	}
}
