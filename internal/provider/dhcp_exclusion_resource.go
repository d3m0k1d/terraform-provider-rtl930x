package provider

import (
	"context"
	"fmt"
	"net/netip"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &dhcpExclusionResource{}
var _ resource.ResourceWithImportState = &dhcpExclusionResource{}

type dhcpExclusionResource struct{ client *client.Client }
type dhcpExclusionModel struct {
	Start types.String `tfsdk:"start_address"`
	End   types.String `tfsdk:"end_address"`
}

func NewDHCPExclusionResource() resource.Resource { return &dhcpExclusionResource{} }

func (r *dhcpExclusionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_dhcp_excluded_address"
}

func (r *dhcpExclusionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one DHCP excluded IPv4 address or inclusive address range. It does not enable the DHCP server.",
		Attributes: map[string]schema.Attribute{
			"start_address": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"end_address":   schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *dhcpExclusionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *dhcpExclusionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	start, end, hasEnd := strings.Cut(req.ID, "-")
	if hasEnd && strings.Contains(end, "-") {
		resp.Diagnostics.AddError("invalid DHCP exclusion ID", "Import ID must be an IPv4 address or start-end IPv4 range.")
		return
	}
	exclusion := client.DHCPExclusion{Start: start}
	if hasEnd {
		exclusion.End = end
	}
	if err := exclusion.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid DHCP exclusion ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("start_address"), exclusion.Start)...)
	if exclusion.End == "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("end_address"), types.StringNull())...)
	} else {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("end_address"), exclusion.End)...)
	}
}

func (m dhcpExclusionModel) exclusion() client.DHCPExclusion {
	exclusion := client.DHCPExclusion{Start: m.Start.ValueString()}
	if !m.End.IsNull() && !m.End.IsUnknown() {
		exclusion.End = m.End.ValueString()
	}
	return exclusion
}

func (r *dhcpExclusionResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *dhcpExclusionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var model dhcpExclusionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	exclusion := model.exclusion()
	if err := exclusion.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid DHCP exclusion", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPExclusions()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP exclusions", err.Error())
		return
	}
	for _, existing := range current {
		if exclusionsOverlap(existing, exclusion) {
			resp.Diagnostics.AddError("DHCP exclusion overlaps existing configuration", "Import an exact existing exclusion instead of adding an overlapping address or range.")
			return
		}
	}
	if err := c.Switch().SetDHCPExclusion(exclusion); err != nil {
		resp.Diagnostics.AddError("create DHCP exclusion", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
}

func (r *dhcpExclusionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var model dhcpExclusionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPExclusions()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP exclusions", err.Error())
		return
	}
	for _, exclusion := range current {
		if exclusion == model.exclusion() {
			resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
			return
		}
	}
	resp.State.RemoveResource(ctx)
}

func (r *dhcpExclusionResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	// Changes to either endpoint force replacement through the schema plan modifiers.
	resp.Diagnostics.AddError("DHCP exclusion replacement required", "Changing an excluded address or range requires replacing the resource.")
}

func (r *dhcpExclusionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var model dhcpExclusionModel
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	exclusion := model.exclusion()
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().DHCPExclusions()
	if err != nil {
		resp.Diagnostics.AddError("read DHCP exclusions", err.Error())
		return
	}
	found := false
	for _, existing := range current {
		if existing == exclusion {
			found = true
			break
		}
	}
	if !found {
		return
	}
	if err := c.Switch().DeleteDHCPExclusion(exclusion); err != nil {
		resp.Diagnostics.AddError("delete DHCP exclusion", err.Error())
	}
}

func exclusionsOverlap(a, b client.DHCPExclusion) bool {
	startA, _ := netip.ParseAddr(a.Start)
	endA := startA
	if a.End != "" {
		endA, _ = netip.ParseAddr(a.End)
	}
	startB, _ := netip.ParseAddr(b.Start)
	endB := startB
	if b.End != "" {
		endB, _ = netip.ParseAddr(b.End)
	}
	return startA.Compare(endB) <= 0 && startB.Compare(endA) <= 0
}
