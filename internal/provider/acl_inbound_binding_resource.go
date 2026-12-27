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
)

var _ resource.Resource = &aclInboundBindingResource{}
var _ resource.ResourceWithImportState = &aclInboundBindingResource{}

type aclInboundBindingResource struct{ client *client.Client }

type aclInboundBindingModel struct {
	Port int64  `tfsdk:"port"`
	Name string `tfsdk:"name"`
}

func NewACLInboundBindingResource() resource.Resource { return &aclInboundBindingResource{} }

func (r *aclInboundBindingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acl_inbound_binding"
}

func (r *aclInboundBindingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Binds an existing named ACL inbound on one physical Ethernet port.",
		Attributes: map[string]schema.Attribute{
			"port": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"name": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *aclInboundBindingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}
	p, ok := req.ProviderData.(*rtl930x)
	if !ok {
		resp.Diagnostics.AddError("invalid provider data", "Unexpected provider data type.")
		return
	}
	r.client = p.client
}

func (r *aclInboundBindingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("invalid import ID", "Expected PORT|ACL_NAME.")
		return
	}
	port, err := strconv.ParseInt(parts[0], 10, 64)
	if err != nil || port < 1 || port > 65535 || parts[1] == "" {
		resp.Diagnostics.AddError("invalid import ID", "Expected a physical port from 1 through 65535 and a non-empty ACL name.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), port)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), parts[1])...)
}

func (r *aclInboundBindingResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func (r *aclInboundBindingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan aclInboundBindingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.Port < 1 || plan.Port > 65535 {
		resp.Diagnostics.AddError("invalid port", "Port must be between 1 and 65535.")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	exists, err := c.Switch().ACLBindingExists(uint16(plan.Port), plan.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL binding", err.Error())
		return
	}
	if exists {
		resp.Diagnostics.AddError("ACL binding already exists", "Refusing to take over an existing inbound ACL binding.")
		return
	}
	if err := c.Switch().SetACLBinding(uint16(plan.Port), plan.Name, true); err != nil {
		resp.Diagnostics.AddError("create ACL binding", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *aclInboundBindingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state aclInboundBindingModel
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
	exists, err := c.Switch().ACLBindingExists(uint16(state.Port), state.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL binding", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *aclInboundBindingResource) Update(_ context.Context, _ resource.UpdateRequest, _ *resource.UpdateResponse) {
}

func (r *aclInboundBindingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state aclInboundBindingModel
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
	exists, err := c.Switch().ACLBindingExists(uint16(state.Port), state.Name)
	if err != nil {
		resp.Diagnostics.AddError("read ACL binding", err.Error())
		return
	}
	if !exists {
		return
	}
	if err := c.Switch().SetACLBinding(uint16(state.Port), state.Name, false); err != nil {
		resp.Diagnostics.AddError("delete ACL binding", err.Error())
	}
}
