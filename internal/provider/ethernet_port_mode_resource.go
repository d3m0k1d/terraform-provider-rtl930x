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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ethernetPortModeResource{}
var _ resource.ResourceWithImportState = &ethernetPortModeResource{}

type ethernetPortModeResource struct{ client *client.Client }
type ethernetPortModeModel struct {
	Port int64        `tfsdk:"port"`
	Mode types.String `tfsdk:"mode"`
}

func NewEthernetPortModeResource() resource.Resource { return &ethernetPortModeResource{} }

func (r *ethernetPortModeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_mode"
}

func (r *ethernetPortModeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages only the configured access, hybrid, or trunk mode of one Ethernet port. VLAN membership, native VLAN, admin state, and description are not managed.",
		Attributes: map[string]schema.Attribute{
			"port": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"mode": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortModeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortModeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	portText, mode, ok := strings.Cut(req.ID, "|")
	port, err := strconv.ParseUint(portText, 10, 16)
	if !ok || err != nil || port == 0 || !validPortMode(mode) {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PORT|access, PORT|hybrid, or PORT|trunk.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), int64(port))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("mode"), mode)...)
}

func (r *ethernetPortModeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortModeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	mode := plan.Mode.ValueString()
	if plan.Port < 1 || plan.Port > 65535 || !validPortMode(mode) {
		resp.Diagnostics.AddError("invalid Ethernet port mode", "port must be between 1 and 65535 and mode must be access, hybrid, or trunk")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().EthernetPortMode(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port mode", err.Error())
		return
	}
	if current != "" {
		resp.Diagnostics.AddError("Ethernet port mode already configured", "Import the existing mode rather than replacing it during create.")
		return
	}
	if err := c.Switch().SetEthernetPortMode(uint16(plan.Port), mode); err != nil {
		resp.Diagnostics.AddError("configure Ethernet port mode", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortModeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortModeModel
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
	mode, err := c.Switch().EthernetPortMode(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port mode", err.Error())
		return
	}
	if mode == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	if mode != state.Mode.ValueString() {
		resp.Diagnostics.AddError("Ethernet port mode drift detected", fmt.Sprintf("port %d is configured as %s, expected %s", state.Port, mode, state.Mode.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortModeResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortModeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortModeModel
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
	mode, err := c.Switch().EthernetPortMode(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port mode", err.Error())
		return
	}
	if mode == "" {
		return
	}
	if mode != state.Mode.ValueString() {
		resp.Diagnostics.AddError("Ethernet port mode drift detected", "refusing to remove a mode that differs from Terraform state")
		return
	}
	if err := c.Switch().SetEthernetPortMode(uint16(state.Port), ""); err != nil {
		resp.Diagnostics.AddError("remove Ethernet port mode", err.Error())
	}
}

func (r *ethernetPortModeResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func validPortMode(mode string) bool {
	return mode == "access" || mode == "hybrid" || mode == "trunk"
}
