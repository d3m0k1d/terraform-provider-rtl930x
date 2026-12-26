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

var _ resource.Resource = &dhcpServerResource{}
var _ resource.ResourceWithImportState = &dhcpServerResource{}

type dhcpServerResource struct{ client *client.Client }
type dhcpServerModel struct {
	Enabled types.Bool `tfsdk:"enabled"`
}

func NewDHCPServerResource() resource.Resource { return &dhcpServerResource{} }

func (r *dhcpServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_server"
}

func (r *dhcpServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages global DHCP server service activation using the `service dhcp` configuration line. It does not configure pools, relay destinations, or Option 82.",
		Attributes:          map[string]schema.Attribute{"enabled": schema.BoolAttribute{Required: true}},
	}
}

func (r *dhcpServerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dhcpServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "service-dhcp" {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be service-dhcp.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("enabled"), true)...)
}

func (r *dhcpServerResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *dhcpServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan dhcpServerModel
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
	current, err := c.Switch().DHCPServerEnabled()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP server state", err.Error())
		return
	}
	if current {
		resp.Diagnostics.AddError("DHCP server already enabled", "Import the existing global service with ID service-dhcp instead of changing it during create.")
		return
	}
	if plan.Enabled.ValueBool() {
		if err := c.Switch().SetDHCPServerEnabled(true); err != nil {
			resp.Diagnostics.AddError("enable DHCP server", err.Error())
			return
		}
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dhcpServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state dhcpServerModel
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
	enabled, err := c.Switch().DHCPServerEnabled()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP server state", err.Error())
		return
	}
	state.Enabled = types.BoolValue(enabled)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *dhcpServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state dhcpServerModel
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
	current, err := c.Switch().DHCPServerEnabled()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP server state", err.Error())
		return
	}
	if current != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("DHCP server state changed", "The setting changed since refresh; run terraform plan again.")
		return
	}
	if err := c.Switch().SetDHCPServerEnabled(plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("update DHCP server", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *dhcpServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state dhcpServerModel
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
	current, err := c.Switch().DHCPServerEnabled()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP server state", err.Error())
		return
	}
	if current != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("DHCP server state changed", "The setting changed since refresh; refusing to disable it.")
		return
	}
	if err := c.Switch().SetDHCPServerEnabled(false); err != nil {
		resp.Diagnostics.AddError("disable DHCP server", err.Error())
	}
}
