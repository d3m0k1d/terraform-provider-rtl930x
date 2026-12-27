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

var _ resource.Resource = &aclIPv4AnyRuleResource{}
var _ resource.ResourceWithImportState = &aclIPv4AnyRuleResource{}

type aclIPv4AnyRuleResource struct{ client *client.Client }
type aclIPv4AnyRuleModel struct {
	Name   types.String `tfsdk:"name"`
	Action types.String `tfsdk:"action"`
}

func NewACLIPv4AnyRuleResource() resource.Resource { return &aclIPv4AnyRuleResource{} }

func (r *aclIPv4AnyRuleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acl_ipv4_any_rule"
}

func (r *aclIPv4AnyRuleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Owns a standalone, unbound extended IPv4 ACL containing exactly one `permit ip any any` or `deny ip any any` rule. It never binds the ACL to an interface. Existing ACLs and ACLs with extra entries or bindings are refused.",
		Attributes: map[string]schema.Attribute{
			"name":   schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
			"action": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *aclIPv4AnyRuleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *aclIPv4AnyRuleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be ACL_NAME|permit or ACL_NAME|deny.")
		return
	}
	rule := client.ACLIPv4AnyRule{Name: parts[0], Action: parts[1]}
	if err := rule.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), rule.Name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("action"), rule.Action)...)
}

func (r *aclIPv4AnyRuleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aclIPv4AnyRuleModel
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
	_, exists, safe, err := c.Switch().ACLIPv4AnyRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("inspect ACL", err.Error())
		return
	}
	if exists || !safe {
		resp.Diagnostics.AddError("ACL already exists", "Refusing to take ownership of an existing ACL; choose an unused name or import only a compatible managed ACL.")
		return
	}
	if err := c.Switch().SetACLIPv4AnyRule(rule, true); err != nil {
		resp.Diagnostics.AddError("create ACL rule", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *aclIPv4AnyRuleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aclIPv4AnyRuleModel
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
	action, exists, safe, err := c.Switch().ACLIPv4AnyRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	if !safe || action != rule.Action {
		resp.Diagnostics.AddError("ACL drift detected", "The ACL is bound, has extra entries, or its rule differs from state; refusing to manage it.")
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *aclIPv4AnyRuleResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *aclIPv4AnyRuleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aclIPv4AnyRuleModel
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
	action, exists, safe, err := c.Switch().ACLIPv4AnyRuleState(rule.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL before delete", err.Error())
		return
	}
	if !exists {
		return
	}
	if !safe || action != rule.Action {
		resp.Diagnostics.AddError("ACL drift detected", "Refusing to delete an ACL that is bound, has extra entries, or differs from state.")
		return
	}
	if err := c.Switch().SetACLIPv4AnyRule(rule, false); err != nil {
		resp.Diagnostics.AddError("delete ACL rule", err.Error())
	}
}

func (r *aclIPv4AnyRuleResource) rule(model aclIPv4AnyRuleModel, addError func(string, string)) (client.ACLIPv4AnyRule, bool) {
	rule := client.ACLIPv4AnyRule{Name: model.Name.ValueString(), Action: model.Action.ValueString()}
	if model.Name.IsUnknown() || model.Action.IsUnknown() {
		addError("invalid ACL rule", "name and action must be known during apply")
		return client.ACLIPv4AnyRule{}, false
	}
	if err := rule.Validate(); err != nil {
		addError("invalid ACL rule", err.Error())
		return client.ACLIPv4AnyRule{}, false
	}
	return rule, true
}

func (r *aclIPv4AnyRuleResource) configured(addError func(string, string)) bool {
	if r.client == nil {
		addError("client is not configured", "the provider client is unavailable")
		return false
	}
	return true
}
