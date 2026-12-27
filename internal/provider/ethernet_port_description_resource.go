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

var _ resource.Resource = &ethernetPortDescriptionResource{}
var _ resource.ResourceWithImportState = &ethernetPortDescriptionResource{}

type ethernetPortDescriptionResource struct{ client *client.Client }
type ethernetPortDescriptionModel struct {
	Port        int64        `tfsdk:"port"`
	Description types.String `tfsdk:"description"`
}

func NewEthernetPortDescriptionResource() resource.Resource {
	return &ethernetPortDescriptionResource{}
}

func (r *ethernetPortDescriptionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_ethernet_port_description"
}

func (r *ethernetPortDescriptionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the description of one physical Ethernet port. The switch accepts descriptions of 1–200 characters.",
		Attributes: map[string]schema.Attribute{
			"port":        schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"description": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ethernetPortDescriptionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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

func (r *ethernetPortDescriptionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	portText, description, ok := strings.Cut(req.ID, "|")
	port, err := strconv.ParseUint(portText, 10, 16)
	if !ok || err != nil || port == 0 || !validEthernetPortDescription(description) {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be PORT|DESCRIPTION with a port from 1 through 65535 and a 1–200 character description.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("port"), int64(port))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("description"), description)...)
}

func (r *ethernetPortDescriptionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ethernetPortDescriptionModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	description := plan.Description.ValueString()
	if plan.Port < 1 || plan.Port > 65535 || !validEthernetPortDescription(description) {
		resp.Diagnostics.AddError("invalid Ethernet port description", "port must be 1–65535 and description must contain 1–200 characters without line breaks")
		return
	}
	c, err := r.connect(ctx)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	current, err := c.Switch().EthernetPortDescription(uint16(plan.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port description", err.Error())
		return
	}
	if current != "" {
		resp.Diagnostics.AddError("Ethernet port description already configured", "Import the existing description instead of replacing it during create.")
		return
	}
	if err := c.Switch().SetEthernetPortDescription(uint16(plan.Port), description); err != nil {
		resp.Diagnostics.AddError("configure Ethernet port description", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ethernetPortDescriptionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ethernetPortDescriptionModel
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
	current, err := c.Switch().EthernetPortDescription(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port description", err.Error())
		return
	}
	if current == "" {
		resp.State.RemoveResource(ctx)
		return
	}
	if current != state.Description.ValueString() {
		resp.Diagnostics.AddError("Ethernet port description drift detected", fmt.Sprintf("port %d has description %q, expected %q", state.Port, current, state.Description.ValueString()))
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ethernetPortDescriptionResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ethernetPortDescriptionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ethernetPortDescriptionModel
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
	current, err := c.Switch().EthernetPortDescription(uint16(state.Port))
	if err != nil {
		resp.Diagnostics.AddError("read Ethernet port description", err.Error())
		return
	}
	if current == "" {
		return
	}
	if current != state.Description.ValueString() {
		resp.Diagnostics.AddError("Ethernet port description drift detected", "refusing to remove a description that differs from Terraform state")
		return
	}
	if err := c.Switch().SetEthernetPortDescription(uint16(state.Port), ""); err != nil {
		resp.Diagnostics.AddError("clear Ethernet port description", err.Error())
	}
}

func (r *ethernetPortDescriptionResource) connect(ctx context.Context) (*client.Client, error) {
	if r.client == nil {
		return nil, fmt.Errorf("client is not configured")
	}
	c := r.client.Fork()
	if err := c.ConnectContext(ctx); err != nil {
		return nil, err
	}
	return c, nil
}

func validEthernetPortDescription(description string) bool {
	return len(description) > 0 && len(description) <= 200 && !strings.ContainsAny(description, "\r\n")
}
