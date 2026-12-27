package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ethernetPortAdminStateResource{}
var _ resource.ResourceWithImportState = &ethernetPortAdminStateResource{}

type ethernetPortAdminStateResource struct{ client *client.Client }
type ethernetPortAdminStateModel struct {
	Port    int64      `tfsdk:"port"`
	Enabled types.Bool `tfsdk:"enabled"`
}

func NewEthernetPortAdminStateResource() resource.Resource { return &ethernetPortAdminStateResource{} }

func (r *ethernetPortAdminStateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_admin_state"
}

func (r *ethernetPortAdminStateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages whether one physical Ethernet port is administratively enabled. This does not report or control physical link state.",
		Attributes: map[string]schema.Attribute{
			"port":    schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"enabled": schema.BoolAttribute{Required: true, PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortAdminStateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortAdminStateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	portText, state, ok := strings.Cut(req.ID, "|")
	port, err := strconv.ParseUint(portText, 10, 16)
	if !ok || err != nil || port == 0 || (state != "up" && state != "down") {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PORT|up or PORT|down.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), int64(port))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("enabled"), state == "up")...)
}

func (r *ethernetPortAdminStateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortAdminStateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Port < 1 || plan.Port > 65535 {
		resp.Diagnostics.AddError("invalid Ethernet port", "port must be between 1 and 65535")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().EthernetPortAdminEnabled(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port administrative state", err.Error())
		return
	}
	if !current {
		resp.Diagnostics.AddError("Ethernet port state already configured", "Import the existing shutdown state instead of replacing it during create.")
		return
	}
	if err := c.Switch().SetEthernetPortAdminEnabled(uint16(plan.Port), plan.Enabled.ValueBool()); err != nil {
		resp.Diagnostics.AddError("configure Ethernet port administrative state", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortAdminStateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortAdminStateModel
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
	current, err := c.Switch().EthernetPortAdminEnabled(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port administrative state", err.Error())
		return
	}
	if current != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("Ethernet port administrative state drift detected", fmt.Sprintf("port %d enabled=%t, expected enabled=%t", state.Port, current, state.Enabled.ValueBool()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortAdminStateResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortAdminStateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortAdminStateModel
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
	current, err := c.Switch().EthernetPortAdminEnabled(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port administrative state", err.Error())
		return
	}
	if current != state.Enabled.ValueBool() {
		resp.Diagnostics.AddError("Ethernet port administrative state drift detected", "refusing to remove a state that differs from Terraform state")
		return
	}
	if err := c.Switch().SetEthernetPortAdminEnabled(uint16(state.Port), true); err != nil {
		resp.Diagnostics.AddError("restore Ethernet port administrative state", err.Error())
	}
}

func (r *ethernetPortAdminStateResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
