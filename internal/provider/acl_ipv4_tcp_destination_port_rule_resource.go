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

var _ resource.Resource = &aclIPv4TCPDestinationPortRuleResource{}
var _ resource.ResourceWithImportState = &aclIPv4TCPDestinationPortRuleResource{}

type aclIPv4TCPDestinationPortRuleResource struct{ client *client.Client }
type aclIPv4TCPDestinationPortRuleModel struct {
	Name            types.String `tfsdk:"name"`
	SourcePrefix    types.String `tfsdk:"source_prefix"`
	DestinationPort types.Int64  `tfsdk:"destination_port"`
}

func NewACLIPv4TCPDestinationPortRuleResource() resource.Resource {
	return &aclIPv4TCPDestinationPortRuleResource{}
}

func (r *aclIPv4TCPDestinationPortRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acl_ipv4_tcp_destination_port_rule"
}

func (r *aclIPv4TCPDestinationPortRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one isolated IPv4 ACL rule permitting TCP from a canonical IPv4 /24 source prefix to any destination on one destination port from 0 through 65535. The ACL must remain unbound and contain no other rules.",
		Attributes: map[string]schema.Attribute{
			"name":             schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"source_prefix":    schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"destination_port": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		},
	}
}

func (r *aclIPv4TCPDestinationPortRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *aclIPv4TCPDestinationPortRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be ACL_NAME|SOURCE_PREFIX|DESTINATION_PORT.")
		return
	}
	port, err := strconv.Atoi(parts[2])
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", "Destination port must be an integer from 0 through 65535.")
		return
	}
	rule := client.ACLIPv4TCPDestinationPortRule{Name: parts[0], Source: parts[1], DestinationPort: port}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_prefix"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("destination_port"), int64(port))...)
}

func (r *aclIPv4TCPDestinationPortRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aclIPv4TCPDestinationPortRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4TCPDestinationPortRule{
		Name: plan.Name.ValueString(), Source: plan.SourcePrefix.ValueString(), DestinationPort: int(plan.DestinationPort.ValueInt64()),
	}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid TCP destination-port ACL rule", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	if _, exists, _, err := c.Switch().ACLIPv4TCPDestinationPortRuleState(rule.Name); err != nil {
		resp.Diagnostics.AddError("read TCP ACL state", err.Error())
		return
	} else if exists {
		resp.Diagnostics.AddError("ACL already exists", "refusing to take over an existing ACL")
		return
	}
	if err := c.Switch().SetACLIPv4TCPDestinationPortRule(rule, true); err != nil {
		resp.Diagnostics.AddError("configure TCP destination-port ACL rule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *aclIPv4TCPDestinationPortRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aclIPv4TCPDestinationPortRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4TCPDestinationPortRule{
		Name: state.Name.ValueString(), Source: state.SourcePrefix.ValueString(), DestinationPort: int(state.DestinationPort.ValueInt64()),
	}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid TCP destination-port ACL state", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4TCPDestinationPortRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read TCP ACL state", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	bound, err := c.Switch().ACLBound(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read TCP ACL binding", err.Error())
		return
	}
	if bound || !safe || actual != rule.Command() {
		resp.Diagnostics.AddError("TCP destination-port ACL drift detected", fmt.Sprintf("ACL %q is bound or differs from the managed rule", rule.Name))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *aclIPv4TCPDestinationPortRuleResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *aclIPv4TCPDestinationPortRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aclIPv4TCPDestinationPortRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4TCPDestinationPortRule{
		Name: state.Name.ValueString(), Source: state.SourcePrefix.ValueString(), DestinationPort: int(state.DestinationPort.ValueInt64()),
	}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid TCP destination-port ACL state", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4TCPDestinationPortRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read TCP ACL state", err.Error())
		return
	}
	if !exists {
		return
	}
	bound, err := c.Switch().ACLBound(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read TCP ACL binding", err.Error())
		return
	}
	if bound || !safe || actual != rule.Command() {
		resp.Diagnostics.AddError("TCP destination-port ACL drift detected", "refusing to remove a bound or modified ACL")
		return
	}
	if err := c.Switch().SetACLIPv4TCPDestinationPortRule(rule, false); err != nil {
		resp.Diagnostics.AddError("remove TCP destination-port ACL rule", err.Error())
	}
}

func (r *aclIPv4TCPDestinationPortRuleResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
