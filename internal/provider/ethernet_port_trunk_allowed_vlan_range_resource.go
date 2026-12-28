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

var _ resource.Resource = &ethernetPortTrunkAllowedVLANRangeResource{}
var _ resource.ResourceWithImportState = &ethernetPortTrunkAllowedVLANRangeResource{}

type ethernetPortTrunkAllowedVLANRangeResource struct{ client *client.Client }
type ethernetPortTrunkAllowedVLANRangeModel struct {
	Port  int64        `tfsdk:"port"`
	Range types.String `tfsdk:"range"`
}

func NewEthernetPortTrunkAllowedVLANRangeResource() resource.Resource {
	return &ethernetPortTrunkAllowedVLANRangeResource{}
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_trunk_allowed_vlan_range"
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Restricts one trunk port to one inclusive numeric VLAN range, such as `2-4`. The port must already be in trunk mode. Deleting this resource restores the default allowed list (all VLANs).",
		Attributes: map[string]schema.Attribute{
			"port":  schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"range": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortTrunkAllowedVLANRangeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	portText, rangeText, ok := strings.Cut(req.ID, "|")
	port, portErr := strconv.ParseUint(portText, 10, 16)
	start, end, rangeErr := parseTrunkVLANRange(rangeText)
	if !ok || portErr != nil || port == 0 || rangeErr != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PORT|START-END with port 1–65535 and VLAN IDs 1–4094 in ascending order.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), int64(port))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("range"), fmt.Sprintf("%d-%d", start, end))...)
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortTrunkAllowedVLANRangeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	start, end, err := parseTrunkVLANRange(plan.Range.ValueString())
	if plan.Port < 1 || plan.Port > 65535 || err != nil {
		resp.Diagnostics.AddError("invalid Ethernet trunk allowed VLAN range", "port must be 1–65535 and range must be START-END with VLAN IDs 1–4094 in ascending order")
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
		resp.Diagnostics.AddError("Ethernet port is not a trunk", "configure the port in trunk mode before managing an allowed VLAN range")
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
	if err := c.Switch().SetEthernetPortTrunkAllowedVLANRange(uint16(plan.Port), start, end, true); err != nil {
		resp.Diagnostics.AddError("configure trunk allowed VLAN range", err.Error())
		return
	}
	plan.Range = types.StringValue(fmt.Sprintf("%d-%d", start, end))
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortTrunkAllowedVLANRangeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	start, end, err := parseTrunkVLANRange(state.Range.ValueString())
	if err != nil || state.Port < 1 || state.Port > 65535 {
		resp.Diagnostics.AddError("invalid trunk allowed VLAN range state", "Terraform state has an invalid port or VLAN range")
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
	wanted := fmt.Sprintf("%d-%d", start, end)
	if mode != "trunk" || !explicit || value != wanted {
		resp.Diagnostics.AddError("trunk allowed VLAN range drift detected", fmt.Sprintf("port %d has mode %q and allowed VLAN setting %q (explicit=%t), expected trunk with range %s", state.Port, mode, value, explicit, wanted))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortTrunkAllowedVLANRangeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	start, end, err := parseTrunkVLANRange(state.Range.ValueString())
	if err != nil || state.Port < 1 || state.Port > 65535 {
		resp.Diagnostics.AddError("invalid trunk allowed VLAN range state", "Terraform state has an invalid port or VLAN range")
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
	wanted := fmt.Sprintf("%d-%d", start, end)
	if mode != "trunk" || !explicit || value != wanted {
		resp.Diagnostics.AddError("trunk allowed VLAN range drift detected", "refusing to remove an allowed VLAN setting that differs from Terraform state")
		return
	}
	if err := c.Switch().SetEthernetPortTrunkAllowedVLANRange(uint16(state.Port), start, end, false); err != nil {
		resp.Diagnostics.AddError("restore default trunk allowed VLAN list", err.Error())
	}
}

func (r *ethernetPortTrunkAllowedVLANRangeResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func parseTrunkVLANRange(value string) (uint16, uint16, error) {
	startText, endText, ok := strings.Cut(value, "-")
	if !ok || strings.Contains(endText, "-") || startText == "" || endText == "" {
		return 0, 0, fmt.Errorf("expected START-END")
	}
	start, startErr := strconv.ParseUint(startText, 10, 16)
	end, endErr := strconv.ParseUint(endText, 10, 16)
	if startErr != nil || endErr != nil || start < 1 || end > 4094 || start >= end {
		return 0, 0, fmt.Errorf("VLAN range must be ascending and between 1 and 4094")
	}
	return uint16(start), uint16(end), nil
}
