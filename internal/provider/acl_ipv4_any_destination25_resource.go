package provider

import (
	"context"
	"fmt"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &aclIPv4AnyDestination25RuleResource{}
var _ resource.ResourceWithImportState = &aclIPv4AnyDestination25RuleResource{}

type aclIPv4AnyDestination25RuleResource struct{ client *client.Client }
type aclIPv4AnyDestination25RuleModel struct {
	Name   types.String `tfsdk:"name"`
	Source types.String `tfsdk:"source_prefix"`
}

func NewACLIPv4AnyDestination25RuleResource() resource.Resource {
	return &aclIPv4AnyDestination25RuleResource{}
}

func (r *aclIPv4AnyDestination25RuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acl_ipv4_any_destination25_rule"
}

func (r *aclIPv4AnyDestination25RuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages exactly one unbound extended ACL rule: `permit ip <canonical IPv4 /25 source> any-destination`. Other masks, destinations, actions and protocols are not supported.",
		Attributes: map[string]schema.Attribute{
			"name":          schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"source_prefix": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *aclIPv4AnyDestination25RuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *aclIPv4AnyDestination25RuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	name, source, ok := strings.Cut(req.ID, "|")
	if !ok || strings.Contains(source, "|") {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be ACL_NAME|SOURCE_PREFIX.")
		return
	}
	rule := client.ACLIPv4AnyDestination25Rule{Name: name, Source: source}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_prefix"), source)...)
}

func (r *aclIPv4AnyDestination25RuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aclIPv4AnyDestination25RuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4AnyDestination25Rule{Name: plan.Name.ValueString(), Source: plan.Source.ValueString()}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid IPv4 /25 ACL rule", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	if _, exists, _, err := c.Switch().ACLIPv4AnyDestination25RuleState(rule.Name); err != nil {
		resp.Diagnostics.AddError("read ACL state", err.Error())
		return
	} else if exists {
		resp.Diagnostics.AddError("ACL already exists", "refusing to take over an existing ACL; choose an unused name")
		return
	}
	if err := c.Switch().SetACLIPv4AnyDestination25Rule(rule, true); err != nil {
		resp.Diagnostics.AddError("create IPv4 /25 ACL rule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *aclIPv4AnyDestination25RuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aclIPv4AnyDestination25RuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4AnyDestination25Rule{Name: state.Name.ValueString(), Source: state.Source.ValueString()}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid IPv4 /25 ACL state", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4AnyDestination25RuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL state", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	bound, err := c.Switch().ACLBound(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL binding", err.Error())
		return
	}
	if !safe || bound || actual != rule.Command() {
		resp.Diagnostics.AddError("IPv4 /25 ACL drift detected", fmt.Sprintf("ACL %q is bound, has extra rules, or differs from expected rule", rule.Name))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *aclIPv4AnyDestination25RuleResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *aclIPv4AnyDestination25RuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aclIPv4AnyDestination25RuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule := client.ACLIPv4AnyDestination25Rule{Name: state.Name.ValueString(), Source: state.Source.ValueString()}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid IPv4 /25 ACL state", err.Error())
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4AnyDestination25RuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL state", err.Error())
		return
	}
	if !exists {
		return
	}
	bound, err := c.Switch().ACLBound(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL binding", err.Error())
		return
	}
	if !safe || bound || actual != rule.Command() {
		resp.Diagnostics.AddError("IPv4 /25 ACL drift detected", "refusing to remove a bound, extended or changed ACL")
		return
	}
	if err := c.Switch().SetACLIPv4AnyDestination25Rule(rule, false); err != nil {
		resp.Diagnostics.AddError("remove IPv4 /25 ACL rule", err.Error())
	}
}

func (r *aclIPv4AnyDestination25RuleResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}
