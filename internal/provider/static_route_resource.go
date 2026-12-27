package provider

import (
	"context"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &staticRouteResource{}
var _ resource.ResourceWithImportState = &staticRouteResource{}

type staticRouteResource struct{ client *client.Client }
type staticRouteModel struct {
	Destination types.String `tfsdk:"destination"`
	NextHop     types.String `tfsdk:"next_hop"`
}

func NewStaticRouteResource() resource.Resource { return &staticRouteResource{} }

func (r *staticRouteResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_static_route"
}

func (r *staticRouteResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages an IPv4 static route using the firmware's confirmed `ip route` command. Route distance and route-map options are not managed.",
		Attributes: map[string]schema.Attribute{
			"destination": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"next_hop":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *staticRouteResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *staticRouteResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	destination, nextHop, ok := strings.Cut(req.ID, "|")
	if !ok || strings.Contains(nextHop, "|") {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be DESTINATION|NEXT_HOP.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("destination"), destination)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("next_hop"), nextHop)...)
}

func (r *staticRouteResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan staticRouteModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	route := client.StaticRoute{Destination: plan.Destination.ValueString(), NextHop: plan.NextHop.ValueString()}
	if err := route.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid static route", err.Error())
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	exists, err := c.Switch().StaticRouteExists(route)
	if err != nil {
		resp.Diagnostics.AddError("read static route", err.Error())
		return
	}
	if exists {
		resp.Diagnostics.AddError("static route already exists", "Import the existing route instead of creating it.")
		return
	}
	if err := c.Switch().SetStaticRoute(route, true); err != nil {
		resp.Diagnostics.AddError("create static route", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *staticRouteResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state staticRouteModel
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
	exists, err := c.Switch().StaticRouteExists(client.StaticRoute{Destination: state.Destination.ValueString(), NextHop: state.NextHop.ValueString()})
	if err != nil {
		resp.Diagnostics.AddError("read static route", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *staticRouteResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *staticRouteResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state staticRouteModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if r.client == nil {
		resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		return
	}
	route := client.StaticRoute{Destination: state.Destination.ValueString(), NextHop: state.NextHop.ValueString()}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	exists, err := c.Switch().StaticRouteExists(route)
	if err != nil {
		resp.Diagnostics.AddError("read static route", err.Error())
		return
	}
	if !exists {
		return
	}
	if err := c.Switch().SetStaticRoute(route, false); err != nil {
		resp.Diagnostics.AddError("delete static route", err.Error())
	}
}
