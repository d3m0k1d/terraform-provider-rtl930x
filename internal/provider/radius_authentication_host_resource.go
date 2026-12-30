package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = (*radiusAuthenticationHostResource)(nil)
var _ resource.ResourceWithImportState = (*radiusAuthenticationHostResource)(nil)

type radiusAuthenticationHostResource struct{ client *client.Client }

type radiusAuthenticationHostModel struct {
	Address types.String `tfsdk:"address"`
}

// NewRADIUSAuthenticationHostResource creates a resource for one bare RADIUS host.
func NewRADIUSAuthenticationHostResource() resource.Resource {
	return &radiusAuthenticationHostResource{}
}

func (r *radiusAuthenticationHostResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_radius_authentication_host"
}

func (r *radiusAuthenticationHostResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one bare RADIUS authentication host by IP address. This resource does not configure a shared secret or other host options, and does not enable 802.1X.",
		Attributes: map[string]schema.Attribute{
			"address": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Canonical IPv4 address of the RADIUS authentication server. Import ID is this address.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *radiusAuthenticationHostResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *radiusAuthenticationHostResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if err := (client.RADIUSAuthenticationHost{Address: req.ID}).Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be one canonical IPv4 address.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("address"), req.ID)...)
}

func (r *radiusAuthenticationHostResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan radiusAuthenticationHostModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	host := client.RADIUSAuthenticationHost{Address: plan.Address.ValueString()}
	if err := host.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS authentication host", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSAuthenticationHostState(host.Address)
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS authentication host", err.Error())
		return
	}
	if present {
		resp.Diagnostics.AddError("RADIUS authentication host already exists", "Import the existing bare host instead of taking it over.")
		return
	}
	if err := sw.Switch().SetRADIUSAuthenticationHost(host, true); err != nil {
		resp.Diagnostics.AddError("create RADIUS authentication host", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *radiusAuthenticationHostResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state radiusAuthenticationHostModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	host := client.RADIUSAuthenticationHost{Address: state.Address.ValueString()}
	if err := host.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS authentication host state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSAuthenticationHostState(host.Address)
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS authentication host", err.Error())
		return
	}
	if !present {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *radiusAuthenticationHostResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *radiusAuthenticationHostResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state radiusAuthenticationHostModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	host := client.RADIUSAuthenticationHost{Address: state.Address.ValueString()}
	if err := host.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS authentication host state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSAuthenticationHostState(host.Address)
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS authentication host", err.Error())
		return
	}
	if !present {
		return
	}
	if err := sw.Switch().SetRADIUSAuthenticationHost(host, false); err != nil {
		resp.Diagnostics.AddError("delete RADIUS authentication host", err.Error())
	}
}

func radiusHostSwitch(
	ctx context.Context,
	configuredClient *client.Client,
	addError func(string, string),
) (*client.Client, bool) {
	sw, err := connectRIPClient(ctx, configuredClient)
	if err != nil {
		addError("connect to switch", err.Error())
		return nil, false
	}
	return sw, true
}
