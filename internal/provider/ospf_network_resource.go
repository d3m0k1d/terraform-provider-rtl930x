package provider

import (
	"context"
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

var _ resource.Resource = &ospfNetworkResource{}
var _ resource.ResourceWithImportState = &ospfNetworkResource{}

type ospfNetworkResource struct{ client *client.Client }

type ospfNetworkModel struct {
	ProcessID types.Int64  `tfsdk:"process_id"`
	Network   types.String `tfsdk:"network"`
	Area      types.String `tfsdk:"area"`
}

func NewOSPFNetworkResource() resource.Resource { return &ospfNetworkResource{} }

func (r *ospfNetworkResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ospf_network"
}

func (r *ospfNetworkResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one IPv4 network-to-area statement in an OSPF process. The process container may remain after the last network is removed.",
		Attributes: map[string]schema.Attribute{
			"process_id": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"network":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"area":       schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ospfNetworkResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ospfNetworkResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PROCESS_ID|NETWORK|AREA.")
		return
	}
	processID, err := strconv.ParseUint(parts[0], 10, 16)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", "PROCESS_ID must be an integer from 1 through 65535.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("process_id"), int64(processID))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("network"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("area"), parts[2])...)
}

func (r *ospfNetworkResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ospfNetworkModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	network, ok := r.network(plan, resp.Diagnostics.AddError)
	if !ok || r.client == nil {
		if r.client == nil {
			resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		}
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	_, exists, err := c.Switch().OSPFNetworkArea(network.ProcessID, network.Prefix)
	if err != nil {
		resp.Diagnostics.AddError("read OSPF network", err.Error())
		return
	}
	if exists {
		resp.Diagnostics.AddError("OSPF network already exists", "Import the existing network statement instead of overwriting it.")
		return
	}
	if err := c.Switch().SetOSPFNetwork(network, true); err != nil {
		resp.Diagnostics.AddError("create OSPF network", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ospfNetworkResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ospfNetworkModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	network, ok := r.network(state, resp.Diagnostics.AddError)
	if !ok || r.client == nil {
		if r.client == nil {
			resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		}
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	area, exists, err := c.Switch().OSPFNetworkArea(network.ProcessID, network.Prefix)
	if err != nil {
		resp.Diagnostics.AddError("read OSPF network", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	if area != network.Area {
		resp.Diagnostics.AddError("OSPF network drift detected", "The configured area differs from Terraform state; review and re-plan before changing it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ospfNetworkResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ospfNetworkResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ospfNetworkModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	network, ok := r.network(state, resp.Diagnostics.AddError)
	if !ok || r.client == nil {
		if r.client == nil {
			resp.Diagnostics.AddError("client is not configured", "the provider client is unavailable")
		}
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	area, exists, err := c.Switch().OSPFNetworkArea(network.ProcessID, network.Prefix)
	if err != nil {
		resp.Diagnostics.AddError("read OSPF network", err.Error())
		return
	}
	if !exists {
		return
	}
	if area != network.Area {
		resp.Diagnostics.AddError("OSPF network drift detected", "Refusing to delete an OSPF statement whose area differs from Terraform state.")
		return
	}
	if err := c.Switch().SetOSPFNetwork(network, false); err != nil {
		resp.Diagnostics.AddError("delete OSPF network", err.Error())
	}
}

func (r *ospfNetworkResource) network(model ospfNetworkModel, addError func(string, string)) (client.OSPFNetwork, bool) {
	if model.ProcessID.IsUnknown() || model.ProcessID.IsNull() || model.ProcessID.ValueInt64() < 1 || model.ProcessID.ValueInt64() > 65535 {
		addError("invalid OSPF process", "process_id must be between 1 and 65535")
		return client.OSPFNetwork{}, false
	}
	network := client.OSPFNetwork{ProcessID: uint16(model.ProcessID.ValueInt64()), Prefix: model.Network.ValueString(), Area: model.Area.ValueString()}
	if err := network.Validate(); err != nil {
		addError("invalid OSPF network", err.Error())
		return client.OSPFNetwork{}, false
	}
	return network, true
}
