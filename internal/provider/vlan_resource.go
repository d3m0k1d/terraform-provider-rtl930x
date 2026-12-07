package provider

import (
	"context"
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &vlanResource{}

type vlanResource struct{ client *client.Client }
type vlanModel struct {
	ID   types.Int64  `tfsdk:"id"`
	Name types.String `tfsdk:"name"`
}

func NewVLANResource() resource.Resource { return &vlanResource{} }
func (r *vlanResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_vlan"
}
func (r *vlanResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"id":   schema.Int64Attribute{Computed: true},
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
	resp.Diagnostics.AddError("VLAN resource not implemented", fmt.Sprintf("cannot create VLAN %q yet", plan.Name.ValueString()))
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
	if err := r.client.Connect(); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer r.client.Close()
	vlans, err := r.client.Switch().ListVLANs()
	if err != nil {
		resp.Diagnostics.AddError("read VLANs", err.Error())
		return
	}
	for _, vlan := range vlans {
		if vlan.Name == state.Name.ValueString() {
			state.ID = types.Int64Value(int64(vlan.ID))
			resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}
func (r *vlanResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {}
func (r *vlanResource) Delete(context.Context, resource.DeleteRequest, *resource.DeleteResponse) {}

var _ = diag.Diagnostics{}
var _ = path.Empty
