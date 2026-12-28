package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripProcessResource{}
var _ resource.ResourceWithImportState = &ripProcessResource{}

type ripProcessResource struct{ client *client.Client }

type ripProcessModel struct {
	ID types.String `tfsdk:"id"`
}

func NewRIPProcessResource() resource.Resource { return &ripProcessResource{} }

func (r *ripProcessResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_process"
}

func (r *ripProcessResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the global RIP process lifecycle. Add RIP prefix statements with `rtl930x_rip_network`; process deletion is refused while RIP settings remain.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
		},
	}
}

func (r *ripProcessResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripProcessResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "rip" {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be `rip`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *ripProcessResource) Create(ctx context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	if exists, _, err := c.Switch().RIPProcessState(); err != nil {
		resp.Diagnostics.AddError("read RIP state", err.Error())
		return
	} else if exists {
		resp.Diagnostics.AddError("RIP process already exists", "Import the existing empty RIP process instead of taking it over.")
		return
	}
	if err := c.Switch().SetRIPProcess(true); err != nil {
		resp.Diagnostics.AddError("enable RIP process", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &ripProcessModel{ID: types.StringValue("rip")})...)
}

func (r *ripProcessResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripProcessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	exists, _, err := c.Switch().RIPProcessState()
	if err != nil {
		resp.Diagnostics.AddError("read RIP state", err.Error())
		return
	}
	if !exists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ripProcessResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripProcessResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ripProcessModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	exists, empty, err := c.Switch().RIPProcessState()
	if err != nil {
		resp.Diagnostics.AddError("read RIP state", err.Error())
		return
	}
	if !exists {
		return
	}
	if !empty {
		resp.Diagnostics.AddError("RIP process drift detected", "The RIP process contains additional settings; refusing to remove it.")
		return
	}
	if err := c.Switch().SetRIPProcess(false); err != nil {
		resp.Diagnostics.AddError("disable RIP process", err.Error())
	}
}
