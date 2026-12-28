package provider

import (
	"context"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &aclIPv4PrefixRuleResource{}
var _ resource.ResourceWithImportState = &aclIPv4PrefixRuleResource{}

type aclIPv4PrefixRuleResource struct{ client *client.Client }
type aclIPv4PrefixRuleModel struct {
	Name              types.String `tfsdk:"name"`
	SourcePrefix      types.String `tfsdk:"source_prefix"`
	DestinationPrefix types.String `tfsdk:"destination_prefix"`
}

func NewACLIPv4PrefixRuleResource() resource.Resource { return &aclIPv4PrefixRuleResource{} }

func (r *aclIPv4PrefixRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acl_ipv4_prefix_rule"
}

func (r *aclIPv4PrefixRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Owns one unbound extended ACL with a single IPv4 `/24` permit rule from `source_prefix` to `destination_prefix`. Other mask lengths, deny rules, extra entries, and ACL bindings are not managed.",
		Attributes: map[string]schema.Attribute{
			"name":               schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"source_prefix":      schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"destination_prefix": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *aclIPv4PrefixRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *aclIPv4PrefixRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be ACL_NAME|SOURCE_PREFIX|DESTINATION_PREFIX.")
		return
	}
	rule := client.ACLIPv4PrefixRule{Name: parts[0], Source: parts[1], Destination: parts[2]}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), rule.Name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_prefix"), rule.Source)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("destination_prefix"), rule.Destination)...)
}

func (r *aclIPv4PrefixRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aclIPv4PrefixRuleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule, ok := r.rule(plan, resp.Diagnostics.AddError)
	if !ok || !r.configured(resp.Diagnostics.AddError) {
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	_, exists, safe, err := c.Switch().ACLIPv4PrefixRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("inspect ACL", err.Error())
		return
	}
	if exists || !safe {
		resp.Diagnostics.AddError("ACL already exists", "Refusing to take ownership of an existing ACL; choose an unused name or import a compatible managed ACL.")
		return
	}
	if err := c.Switch().SetACLIPv4PrefixRule(rule, true); err != nil {
		resp.Diagnostics.AddError("create ACL rule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *aclIPv4PrefixRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aclIPv4PrefixRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule, ok := r.rule(state, resp.Diagnostics.AddError)
	if !ok || !r.configured(resp.Diagnostics.AddError) {
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4PrefixRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL", err.Error())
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
		resp.Diagnostics.AddError("ACL drift detected", "The ACL is bound, has extra entries, or its rule differs from state; refusing to manage it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *aclIPv4PrefixRuleResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *aclIPv4PrefixRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aclIPv4PrefixRuleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	rule, ok := r.rule(state, resp.Diagnostics.AddError)
	if !ok || !r.configured(resp.Diagnostics.AddError) {
		return
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	actual, exists, safe, err := c.Switch().ACLIPv4PrefixRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL before delete", err.Error())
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
		resp.Diagnostics.AddError("ACL drift detected", "Refusing to delete an ACL that is bound, has extra entries, or differs from state.")
		return
	}
	if err := c.Switch().SetACLIPv4PrefixRule(rule, false); err != nil {
		resp.Diagnostics.AddError("delete ACL rule", err.Error())
	}
}

func (r *aclIPv4PrefixRuleResource) rule(model aclIPv4PrefixRuleModel, addError func(string, string)) (client.ACLIPv4PrefixRule, bool) {
	rule := client.ACLIPv4PrefixRule{Name: model.Name.ValueString(), Source: model.SourcePrefix.ValueString(), Destination: model.DestinationPrefix.ValueString()}
	if model.Name.IsUnknown() || model.SourcePrefix.IsUnknown() || model.DestinationPrefix.IsUnknown() {
		addError("invalid ACL rule", "name and both prefixes must be known during apply")
		return client.ACLIPv4PrefixRule{}, false
	}
	if err := rule.Validate(); err != nil {
		addError("invalid ACL rule", err.Error())
		return client.ACLIPv4PrefixRule{}, false
	}
	return rule, true
}

func (r *aclIPv4PrefixRuleResource) configured(addError func(string, string)) bool {
	if r.client == nil {
		addError("client is not configured", "the provider client is unavailable")
		return false
	}
	return true
}
