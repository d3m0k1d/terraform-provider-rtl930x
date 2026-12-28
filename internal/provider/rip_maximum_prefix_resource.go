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
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripMaximumPrefixResource{}
var _ resource.ResourceWithImportState = &ripMaximumPrefixResource{}

type ripMaximumPrefixResource struct{ client *client.Client }

type ripMaximumPrefixModel struct {
	Maximum        types.Int64 `tfsdk:"maximum"`
	WarningPercent types.Int64 `tfsdk:"warning_percent"`
}

func NewRIPMaximumPrefixResource() resource.Resource { return &ripMaximumPrefixResource{} }

func (r *ripMaximumPrefixResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_maximum_prefix"
}

func (r *ripMaximumPrefixResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages tested RIP `maximum-prefix MAXIMUM` and `maximum-prefix MAXIMUM WARNING_PERCENT` forms. The maximum is 1–65535. Omit `warning_percent` to use the firmware default; an explicit warning percentage must be 1–100.",
		Attributes: map[string]schema.Attribute{
			"maximum":         schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"warning_percent": schema.Int64Attribute{Optional: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		},
	}
}

func (r *ripMaximumPrefixResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripMaximumPrefixResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	fields := strings.Split(req.ID, "|")
	if len(fields) != 1 && len(fields) != 2 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be MAXIMUM or MAXIMUM|WARNING_PERCENT.")
		return
	}
	maximum, maxErr := strconv.Atoi(fields[0])
	warning := 0
	var warningErr error
	if len(fields) == 2 {
		warning, warningErr = strconv.Atoi(fields[1])
	}
	setting := client.RIPMaximumPrefix{Maximum: maximum, WarningPercent: warning}
	if maxErr != nil || warningErr != nil || setting.Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must contain maximum 1–65535 and, when present, warning percentage 1–100.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("maximum"), int64(maximum))...)
	if len(fields) == 2 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("warning_percent"), int64(warning))...)
	}
}

func (r *ripMaximumPrefixResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripMaximumPrefixModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripMaximumPrefixSetting(plan)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP maximum-prefix setting", err.Error())
		return
	}
	createRIPProcessSetting(
		ctx, r.client, setting, plan,
		func(sw *client.Switch) (bool, bool, error) {
			processExists, _, configured, err := sw.RIPMaximumPrefixState()
			return processExists, configured, err
		},
		(*client.Switch).SetRIPMaximumPrefix, resp,
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP maximum-prefix",
			configuredTitle:  "RIP maximum-prefix already exists",
			configuredDetail: "Import the existing setting instead of taking it over.",
			createSetting:    "create RIP maximum-prefix",
		},
	)
}

func (r *ripMaximumPrefixResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessSettingResource[ripMaximumPrefixModel, client.RIPMaximumPrefix](
		ctx, req, resp, r.client,
		func(model ripMaximumPrefixModel) (client.RIPMaximumPrefix, error) {
			return ripMaximumPrefixSetting(model), nil
		},
		func(setting client.RIPMaximumPrefix) error { return setting.Validate() },
		(*client.Switch).RIPMaximumPrefixState,
		"invalid RIP maximum-prefix state",
		ripProcessSettingReadMessages[client.RIPMaximumPrefix]{
			readSetting: "read RIP maximum-prefix", driftTitle: "RIP maximum-prefix drift detected",
			readDriftDetail: func(client.RIPMaximumPrefix, client.RIPMaximumPrefix) string {
				return "actual setting differs from the managed values"
			},
			deleteDriftDetail: func(client.RIPMaximumPrefix, client.RIPMaximumPrefix) string {
				return "refusing to remove a changed setting"
			},
			removeSetting: "remove RIP maximum-prefix",
		},
	)
}

func (r *ripMaximumPrefixResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripMaximumPrefixResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessSettingResource(
		ctx, req, resp, r.client,
		func(state ripMaximumPrefixModel) (client.RIPMaximumPrefix, error) {
			return ripMaximumPrefixSetting(state), nil
		},
		func(setting client.RIPMaximumPrefix) error { return setting.Validate() },
		(*client.Switch).RIPMaximumPrefixState,
		func(sw *client.Switch, setting client.RIPMaximumPrefix, present bool) error {
			return sw.SetRIPMaximumPrefix(setting, present)
		},
		"invalid RIP maximum-prefix state",
		ripProcessSettingReadMessages[client.RIPMaximumPrefix]{
			readSetting: "read RIP maximum-prefix",
			driftTitle:  "RIP maximum-prefix drift detected",
			deleteDriftDetail: func(client.RIPMaximumPrefix, client.RIPMaximumPrefix) string {
				return "refusing to remove a changed setting"
			},
			removeSetting: "remove RIP maximum-prefix",
		},
	)
}

func ripMaximumPrefixSetting(model ripMaximumPrefixModel) client.RIPMaximumPrefix {
	return client.RIPMaximumPrefix{Maximum: int(model.Maximum.ValueInt64()), WarningPercent: int(model.WarningPercent.ValueInt64())}
}
