package provider

import (
	"context"
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &dhcpRelayOptionResource{}
var _ resource.ResourceWithImportState = &dhcpRelayOptionResource{}

type dhcpRelayOptionResource struct{ client *client.Client }
type dhcpRelayOptionModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

func NewDHCPRelayOptionResource() resource.Resource { return &dhcpRelayOptionResource{} }

func (r *dhcpRelayOptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_relay_option82"
}

func (r *dhcpRelayOptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages only the DHCP relay-side Option 82 flag. It does not enable the DHCP server or relay service.",
		Attributes: map[string]schema.Attribute{
			"enabled": schema.BoolAttribute{Required: true},
		},
	}
}

func (r *dhcpRelayOptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dhcpRelayOptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "option-82" {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be option-82.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("enabled"), true)...)
}

func (r *dhcpRelayOptionResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *dhcpRelayOptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dhcpRelayOptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP relay option 82", err.Error())
		return
	}
	if status.RelayOptionEnabled {
		resp.Diagnostics.AddError("DHCP relay option 82 exists", "Import it with ID option-82 instead of overwriting it.")
		return
	}
	if plan.Enabled.ValueBool() {
		if err := c.Switch().SetDHCPRelayOption82(true); err != nil {
			resp.Diagnostics.AddError("enable DHCP relay option 82", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dhcpRelayOptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dhcpRelayOptionModel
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
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP relay option 82", err.Error())
		return
	}
	state.Enabled = types.BoolValue(status.RelayOptionEnabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dhcpRelayOptionResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dhcpRelayOptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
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
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP relay option 82", err.Error())
		return
	}
	if status.RelayOptionEnabled != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("DHCP relay option 82 changed", "The setting changed since refresh; run terraform plan again.")
		return
	}
	if err := c.Switch().SetDHCPRelayOption82(plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("update DHCP relay option 82", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dhcpRelayOptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dhcpRelayOptionModel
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
	status, err := c.Switch().DHCPRelayInformation()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP relay option 82", err.Error())
		return
	}
	if status.RelayOptionEnabled != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("DHCP relay option 82 changed", "The setting changed since refresh; refusing to change it.")
		return
	}
	if err := c.Switch().SetDHCPRelayOption82(false); err != nil {
		resp.Diagnostics.AddError("disable DHCP relay option 82", err.Error())
	}
}
