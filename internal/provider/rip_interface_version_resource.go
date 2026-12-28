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

var _ resource.Resource = &ripInterfaceVersionResource{}
var _ resource.ResourceWithImportState = &ripInterfaceVersionResource{}

type ripInterfaceVersionResource struct{ client *client.Client }

type ripInterfaceVersionModel struct {
	Interface types.String `tfsdk:"interface"`
	Direction types.String `tfsdk:"direction"`
	Version   types.String `tfsdk:"version"`
}

func NewRIPInterfaceVersionResource() resource.Resource { return &ripInterfaceVersionResource{} }

func (r *ripInterfaceVersionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_interface_version"
}

func (r *ripInterfaceVersionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages a firmware-tested RIP send or receive version on `Vlan1`: send supports `1`, `1-compatible`, and `2`; receive supports `1` and `2`. Other interfaces or values are not supported. The setting is independent of the global RIP process resource.",
		Attributes: map[string]schema.Attribute{
			"interface": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"direction": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"version":   schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ripInterfaceVersionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripInterfaceVersionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be INTERFACE|DIRECTION|VERSION.")
		return
	}
	setting := client.RIPInterfaceVersion{Interface: parts[0], Direction: parts[1], Version: parts[2]}
	if setting.Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Supported IDs are Vlan1|send|1, Vlan1|send|1-compatible, Vlan1|send|2, Vlan1|receive|1, and Vlan1|receive|2.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("interface"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("direction"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("version"), parts[2])...)
}

func (r *ripInterfaceVersionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripInterfaceVersionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RIPInterfaceVersion{Interface: plan.Interface.ValueString(), Direction: plan.Direction.ValueString(), Version: plan.Version.ValueString()}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface version", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceVersionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface version", err.Error())
		return
	}
	if configured {
		resp.Diagnostics.AddError("RIP interface version already exists", "Import the existing setting instead of taking it over.")
		return
	}
	if err := c.Switch().SetRIPInterfaceVersion(setting, true); err != nil {
		resp.Diagnostics.AddError("create RIP interface version", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ripInterfaceVersionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripInterfaceVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RIPInterfaceVersion{Interface: state.Interface.ValueString(), Direction: state.Direction.ValueString(), Version: state.Version.ValueString()}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface version state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceVersionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface version", err.Error())
		return
	}
	if !configured {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ripInterfaceVersionResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripInterfaceVersionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ripInterfaceVersionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RIPInterfaceVersion{Interface: state.Interface.ValueString(), Direction: state.Direction.ValueString(), Version: state.Version.ValueString()}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface version state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceVersionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface version", err.Error())
		return
	}
	if !configured {
		return
	}
	if err := c.Switch().SetRIPInterfaceVersion(setting, false); err != nil {
		resp.Diagnostics.AddError("remove RIP interface version", err.Error())
	}
}
