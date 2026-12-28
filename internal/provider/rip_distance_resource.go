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

var _ resource.Resource = &ripDistanceResource{}
var _ resource.ResourceWithImportState = &ripDistanceResource{}

type ripDistanceResource struct{ client *client.Client }

type ripDistanceModel struct {
	Value        types.Int64  `tfsdk:"value"`
	SourcePrefix types.String `tfsdk:"source_prefix"`
}

func NewRIPDistanceResource() resource.Resource { return &ripDistanceResource{} }

func (r *ripDistanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_distance"
}

func (r *ripDistanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one exact RIP distance setting: process-wide `distance VALUE` or source-prefix `distance VALUE PREFIX`. The distance is 1–255; source prefixes must be canonical IPv4 prefixes. ACL-qualified forms are not managed.",
		Attributes: map[string]schema.Attribute{
			"value":         schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"source_prefix": schema.StringAttribute{Optional: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		},
	}
}

func (r *ripDistanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripDistanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	fields := strings.Split(req.ID, "|")
	if len(fields) != 1 && len(fields) != 2 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be VALUE or VALUE|SOURCE_PREFIX.")
		return
	}
	value, err := strconv.Atoi(fields[0])
	setting := client.RIPDistance{Value: value}
	if len(fields) == 2 {
		setting.SourcePrefix = fields[1]
	}
	if err != nil || setting.Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must contain a distance of 1–255 and, when present, a canonical IPv4 source prefix.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("value"), int64(value))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source_prefix"), setting.SourcePrefix)...)
}

func (r *ripDistanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripDistanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripDistanceSetting(plan)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP distance", err.Error())
		return
	}
	createRIPProcessSetting(
		ctx, r.client, setting, plan,
		func(sw *client.Switch) (bool, bool, error) {
			processExists, _, configured, err := sw.RIPDistanceState()
			return processExists, configured, err
		},
		(*client.Switch).SetRIPDistance, resp,
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP distance",
			configuredTitle:  "RIP distance already exists",
			configuredDetail: "Import the existing setting instead of taking it over.",
			createSetting:    "create RIP distance",
		},
	)
}

func (r *ripDistanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessSettingResource[ripDistanceModel, client.RIPDistance](
		ctx, req, resp, r.client,
		func(model ripDistanceModel) (client.RIPDistance, error) {
			return ripDistanceSetting(model), nil
		},
		func(setting client.RIPDistance) error { return setting.Validate() },
		(*client.Switch).RIPDistanceState,
		"invalid RIP distance state",
		ripProcessSettingReadMessages[client.RIPDistance]{
			readSetting: "read RIP distance", driftTitle: "RIP distance drift detected",
			readDriftDetail: func(client.RIPDistance, client.RIPDistance) string {
				return "actual setting differs from the managed value"
			},
			deleteDriftDetail: func(client.RIPDistance, client.RIPDistance) string { return "refusing to remove a changed setting" },
			removeSetting:     "remove RIP distance",
		},
	)
}

func (r *ripDistanceResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripDistanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessSettingResource(
		ctx, req, resp, r.client,
		func(state ripDistanceModel) (client.RIPDistance, error) {
			return ripDistanceSetting(state), nil
		},
		func(setting client.RIPDistance) error { return setting.Validate() },
		(*client.Switch).RIPDistanceState,
		func(sw *client.Switch, setting client.RIPDistance, present bool) error {
			return sw.SetRIPDistance(setting, present)
		},
		"invalid RIP distance state",
		ripProcessSettingReadMessages[client.RIPDistance]{
			readSetting: "read RIP distance",
			driftTitle:  "RIP distance drift detected",
			readDriftDetail: func(client.RIPDistance, client.RIPDistance) string {
				return "actual setting differs from the managed value"
			},
			deleteDriftDetail: func(client.RIPDistance, client.RIPDistance) string { return "refusing to remove a changed setting" },
			removeSetting:     "remove RIP distance",
		},
	)
}

func ripDistanceSetting(model ripDistanceModel) client.RIPDistance {
	return client.RIPDistance{Value: int(model.Value.ValueInt64()), SourcePrefix: model.SourcePrefix.ValueString()}
}
