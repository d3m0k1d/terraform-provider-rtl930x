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
)

var _ resource.Resource = &ethernetPortAccessVLANResource{}
var _ resource.ResourceWithImportState = &ethernetPortAccessVLANResource{}

type ethernetPortAccessVLANResource struct{ client *client.Client }
type ethernetPortAccessVLANModel struct {
	Port int64 `tfsdk:"port"`
	VLAN int64 `tfsdk:"vlan"`
}

func NewEthernetPortAccessVLANResource() resource.Resource { return &ethernetPortAccessVLANResource{} }

func (r *ethernetPortAccessVLANResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_access_vlan"
}

func (r *ethernetPortAccessVLANResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the access VLAN of one physical Ethernet port. VLAN 1 is the switch default; deleting this resource restores that default.",
		Attributes: map[string]schema.Attribute{
			"port": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"vlan": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortAccessVLANResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortAccessVLANResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	portText, vlanText, ok := strings.Cut(req.ID, "|")
	port, portErr := strconv.ParseUint(portText, 10, 16)
	vlan, vlanErr := strconv.ParseUint(vlanText, 10, 16)
	if !ok || portErr != nil || vlanErr != nil || port == 0 || vlan < 1 || vlan > 4094 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PORT|VLAN with port 1–65535 and VLAN 1–4094.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), int64(port))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("vlan"), int64(vlan))...)
}

func (r *ethernetPortAccessVLANResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortAccessVLANModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Port < 1 || plan.Port > 65535 || plan.VLAN < 1 || plan.VLAN > 4094 {
		resp.Diagnostics.AddError("invalid Ethernet port access VLAN", "port must be 1–65535 and VLAN must be 1–4094")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().EthernetPortAccessVLAN(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port access VLAN", err.Error())
		return
	}
	if current != 1 {
		resp.Diagnostics.AddError("Ethernet port access VLAN already configured", "Import the existing access VLAN instead of replacing it during create.")
		return
	}
	if err := c.Switch().SetEthernetPortAccessVLAN(uint16(plan.Port), uint16(plan.VLAN)); err != nil {
		resp.Diagnostics.AddError("configure Ethernet port access VLAN", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortAccessVLANResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortAccessVLANModel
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
	current, err := c.Switch().EthernetPortAccessVLAN(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port access VLAN", err.Error())
		return
	}
	if current != uint16(state.VLAN) {
		resp.Diagnostics.AddError("Ethernet port access VLAN drift detected", fmt.Sprintf("port %d has access VLAN %d, expected %d", state.Port, current, state.VLAN))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortAccessVLANResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortAccessVLANResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortAccessVLANModel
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
	current, err := c.Switch().EthernetPortAccessVLAN(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port access VLAN", err.Error())
		return
	}
	if current != uint16(state.VLAN) {
		resp.Diagnostics.AddError("Ethernet port access VLAN drift detected", "refusing to remove an access VLAN that differs from Terraform state")
		return
	}
	if err := c.Switch().ClearEthernetPortAccessVLAN(uint16(state.Port)); err != nil {
		resp.Diagnostics.AddError("clear Ethernet port access VLAN", err.Error())
	}
}

func (r *ethernetPortAccessVLANResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
