package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripDefaultInformationResource{}
var _ resource.ResourceWithImportState = &ripDefaultInformationResource{}

type ripDefaultInformationResource struct{ client *client.Client }

type ripDefaultInformationModel struct {
	ID types.String `tfsdk:"id"`
}

func NewRIPDefaultInformationResource() resource.Resource { return &ripDefaultInformationResource{} }

func (r *ripDefaultInformationResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_default_information"
}

func (r *ripDefaultInformationResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Enables the exact RIP `default-information originate` statement. This can advertise a default route when RIP is active; review routing impact before applying.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
		},
	}
}

func (r *ripDefaultInformationResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripDefaultInformationResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID != "originate" {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be `originate`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
}

func (r *ripDefaultInformationResource) Create(ctx context.Context, _ resource.CreateRequest, resp *resource.CreateResponse) {
	plan := &ripDefaultInformationModel{ID: types.StringValue("originate")}
	createRIPProcessSetting(
		ctx, r.client, "originate", plan,
		func(sw *client.Switch) (bool, bool, error) { return sw.RIPDefaultInformationState() },
		func(sw *client.Switch, _ string, present bool) error {
			return sw.SetRIPDefaultInformation(present)
		},
		resp,
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP default-information",
			configuredTitle:  "RIP default-information already exists",
			configuredDetail: "Import the existing setting instead of taking it over.",
			createSetting:    "create RIP default-information",
		},
	)
}

func (r *ripDefaultInformationResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripDefaultInformationModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	present, valid := inspectRIPProcessReference(
		ctx, r.client,
		func(sw *client.Switch) (bool, bool, error) { return sw.RIPDefaultInformationState() },
		false, func() { resp.State.RemoveResource(ctx) }, nil,
		resp.Diagnostics.AddError, "read RIP default-information", "",
	)
	if present && valid && !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

func (r *ripDefaultInformationResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripDefaultInformationResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	inspectRIPProcessReference(
		ctx, r.client,
		func(sw *client.Switch) (bool, bool, error) { return sw.RIPDefaultInformationState() },
		true, nil,
		func(sw *client.Switch) error { return sw.SetRIPDefaultInformation(false) },
		resp.Diagnostics.AddError, "read RIP default-information", "remove RIP default-information",
	)
}
