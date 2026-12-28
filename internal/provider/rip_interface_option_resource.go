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

var _ resource.Resource = &ripInterfaceOptionResource{}
var _ resource.ResourceWithImportState = &ripInterfaceOptionResource{}

type ripInterfaceOptionResource struct{ client *client.Client }

type ripInterfaceOptionModel struct {
	Interface types.String `tfsdk:"interface"`
	Option    types.String `tfsdk:"option"`
	Prefix    types.String `tfsdk:"prefix"`
	Value     types.String `tfsdk:"value"`
}

func NewRIPInterfaceOptionResource() resource.Resource { return &ripInterfaceOptionResource{} }

func (r *ripInterfaceOptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_interface_option"
}

func (r *ripInterfaceOptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages exact lifecycle-tested RIP interface options on `Vlan1`: packet controls, split horizon, one authentication selector or value, and canonical IPv4 aggregates. Authentication selectors are mutually exclusive. Key-chain binding state is supported, but this does not establish operational key-based authentication; key-string configuration remains unavailable on the tested firmware. Other interfaces and untested forms are not managed.",
		Attributes: map[string]schema.Attribute{
			"interface": schema.StringAttribute{MarkdownDescription: "Exact tested interface name `Vlan1`.", Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"option":    schema.StringAttribute{MarkdownDescription: "One of `send-packet-disabled`, `receive-packet-disabled`, `split-horizon-disabled`, `cisco-compatible-authentication`, `authentication-md5`, `authentication-text`, `authentication-string`, `authentication-key-chain`, or `aggregate-address`. Configure at most one authentication selector or value.", Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"prefix":    schema.StringAttribute{MarkdownDescription: "Required only for `aggregate-address`; canonical IPv4 `/23`, `/24`, `/25`, `/26`, or `/30` prefix.", Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"value":     schema.StringAttribute{MarkdownDescription: "For `authentication-string`, a sensitive string (1–16 visible ASCII characters). For `authentication-key-chain`, the key-chain name. Key-chain binding is not proof of working key authentication; firmware key-string configuration is unsupported.", Optional: true, Sensitive: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ripInterfaceOptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripInterfaceOptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) < 2 || len(parts) > 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be INTERFACE|OPTION, INTERFACE|aggregate-address|PREFIX, or Vlan1|authentication-string|VALUE.")
		return
	}
	setting := client.RIPInterfaceOption{Interface: parts[0], Option: parts[1]}
	if len(parts) == 3 {
		switch setting.Option {
		case client.RIPInterfaceOptionAuthenticationString, client.RIPInterfaceOptionAuthenticationKeyChain:
			setting.Value = parts[2]
		default:
			setting.Prefix = parts[2]
		}
	}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("interface"), setting.Interface)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("option"), setting.Option)...)
	if setting.Prefix != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("prefix"), setting.Prefix)...)
	}
	if setting.Value != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("value"), types.StringValue(setting.Value))...)
	}
}

func (r *ripInterfaceOptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripInterfaceOptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripInterfaceOptionFromModel(plan)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface option", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceOptionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface option", err.Error())
		return
	}
	if configured {
		resp.Diagnostics.AddError("RIP interface option already exists", "Import the existing setting instead of taking it over.")
		return
	}
	if err := c.Switch().SetRIPInterfaceOption(setting, true); err != nil {
		resp.Diagnostics.AddError("create RIP interface option", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ripInterfaceOptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripInterfaceOptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripInterfaceOptionFromModel(state)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface option state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceOptionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface option", err.Error())
		return
	}
	if !configured {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ripInterfaceOptionResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripInterfaceOptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ripInterfaceOptionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripInterfaceOptionFromModel(state)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP interface option state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPInterfaceOptionState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP interface option", err.Error())
		return
	}
	if !configured {
		return
	}
	if err := c.Switch().SetRIPInterfaceOption(setting, false); err != nil {
		resp.Diagnostics.AddError("remove RIP interface option", err.Error())
	}
}

func ripInterfaceOptionFromModel(model ripInterfaceOptionModel) client.RIPInterfaceOption {
	return client.RIPInterfaceOption{
		Interface: model.Interface.ValueString(),
		Option:    model.Option.ValueString(),
		Prefix:    model.Prefix.ValueString(),
		Value:     model.Value.ValueString(),
	}
}
