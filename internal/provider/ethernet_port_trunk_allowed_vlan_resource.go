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

var _ resource.Resource = &ethernetPortTrunkAllowedVLANResource{}
var _ resource.ResourceWithImportState = &ethernetPortTrunkAllowedVLANResource{}

type ethernetPortTrunkAllowedVLANResource struct{ client *client.Client }
type ethernetPortTrunkAllowedVLANModel struct {
	Port int64 `tfsdk:"port"`
	VLAN int64 `tfsdk:"vlan"`
}

func NewEthernetPortTrunkAllowedVLANResource() resource.Resource {
	return &ethernetPortTrunkAllowedVLANResource{}
}

func (r *ethernetPortTrunkAllowedVLANResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_trunk_allowed_vlan"
}

func (r *ethernetPortTrunkAllowedVLANResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Restricts one trunk port to exactly one numeric allowed VLAN. The port must already be in trunk mode. Deleting this resource restores the switch default allowed list (all VLANs).",
		Attributes: map[string]schema.Attribute{
			"port": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"vlan": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortTrunkAllowedVLANResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortTrunkAllowedVLANResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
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

func (r *ethernetPortTrunkAllowedVLANResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortTrunkAllowedVLANModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Port < 1 || plan.Port > 65535 || plan.VLAN < 1 || plan.VLAN > 4094 {
		resp.Diagnostics.AddError("invalid Ethernet trunk allowed VLAN", "port must be 1–65535 and VLAN must be 1–4094")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	mode, err := c.Switch().EthernetPortMode(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port mode", err.Error())
		return
	}
	if mode != "trunk" {
		resp.Diagnostics.AddError("Ethernet port is not a trunk", "configure the port in trunk mode before managing an allowed VLAN")
		return
	}
	current, explicit, err := c.Switch().EthernetPortTrunkAllowedVLAN(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read trunk allowed VLAN", err.Error())
		return
	}
	if explicit {
		resp.Diagnostics.AddError("trunk allowed VLAN already configured", fmt.Sprintf("port %d has explicit allowed setting %q; import or remove it before create", plan.Port, current))
		return
	}
	if err := c.Switch().SetEthernetPortTrunkAllowedVLAN(uint16(plan.Port), uint16(plan.VLAN), true); err != nil {
		resp.Diagnostics.AddError("configure trunk allowed VLAN", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortTrunkAllowedVLANResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortTrunkAllowedVLANModel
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
	value, explicit, err := c.Switch().EthernetPortTrunkAllowedVLAN(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read trunk allowed VLAN", err.Error())
		return
	}
	wanted := strconv.FormatInt(state.VLAN, 10)
	if mode != "trunk" || !explicit || value != wanted {
		resp.Diagnostics.AddError("trunk allowed VLAN drift detected", fmt.Sprintf("port %d has mode %q and allowed VLAN setting %q (explicit=%t), expected trunk with VLAN %s", state.Port, mode, value, explicit, wanted))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortTrunkAllowedVLANResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortTrunkAllowedVLANResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortTrunkAllowedVLANModel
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
	value, explicit, err := c.Switch().EthernetPortTrunkAllowedVLAN(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read trunk allowed VLAN", err.Error())
		return
	}
	wanted := strconv.FormatInt(state.VLAN, 10)
	if mode != "trunk" || !explicit || value != wanted {
		resp.Diagnostics.AddError("trunk allowed VLAN drift detected", "refusing to remove an allowed VLAN setting that differs from Terraform state")
		return
	}
	if err := c.Switch().SetEthernetPortTrunkAllowedVLAN(uint16(state.Port), uint16(state.VLAN), false); err != nil {
		resp.Diagnostics.AddError("restore default trunk allowed VLAN list", err.Error())
	}
}

func (r *ethernetPortTrunkAllowedVLANResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
