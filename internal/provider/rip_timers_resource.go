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

var _ resource.Resource = &ripTimersResource{}
var _ resource.ResourceWithImportState = &ripTimersResource{}

type ripTimersResource struct{ client *client.Client }

type ripTimersModel struct {
	Update  types.Int64 `tfsdk:"update"`
	Timeout types.Int64 `tfsdk:"timeout"`
	Garbage types.Int64 `tfsdk:"garbage"`
}

func NewRIPTimersResource() resource.Resource { return &ripTimersResource{} }

func (r *ripTimersResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_timers"
}

func (r *ripTimersResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the three-value RIP `timers basic` form. Firmware help reports a minimum of 5 seconds for each value; the resource does not enforce ordering between update, timeout, and garbage collection timers.",
		Attributes: map[string]schema.Attribute{
			"update":  schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"timeout": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
			"garbage": schema.Int64Attribute{Required: true, PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()}},
		},
	}
}

func (r *ripTimersResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripTimersResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	fields := strings.Split(req.ID, "|")
	if len(fields) != 3 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be UPDATE|TIMEOUT|GARBAGE.")
		return
	}
	values := [3]int{}
	for i, field := range fields {
		value, err := strconv.Atoi(field)
		if err != nil {
			resp.Diagnostics.AddError("invalid import ID", "All timer values must be integers of at least 5 seconds.")
			return
		}
		values[i] = value
	}
	setting := client.RIPTimers{Update: values[0], Timeout: values[1], Garbage: values[2]}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("update"), int64(values[0]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("timeout"), int64(values[1]))...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("garbage"), int64(values[2]))...)
}

func (r *ripTimersResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripTimersModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := ripTimersSetting(plan)
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RIP basic timers", err.Error())
		return
	}
	createRIPProcessSetting(
		ctx, r.client, setting, plan,
		func(sw *client.Switch) (bool, bool, error) {
			processExists, _, configured, err := sw.RIPTimersState()
			return processExists, configured, err
		},
		(*client.Switch).SetRIPTimers, resp,
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP basic timers",
			configuredTitle:  "RIP basic timers already exist",
			configuredDetail: "Import the existing timer setting instead of taking it over.",
			createSetting:    "create RIP basic timers",
		},
	)
}

func (r *ripTimersResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessSettingResource[ripTimersModel, client.RIPTimers](
		ctx, req, resp, r.client,
		func(model ripTimersModel) (client.RIPTimers, error) {
			return ripTimersSetting(model), nil
		},
		func(setting client.RIPTimers) error { return setting.Validate() },
		(*client.Switch).RIPTimersState,
		"invalid RIP basic timer state",
		ripProcessSettingReadMessages[client.RIPTimers]{
			readSetting: "read RIP basic timers", driftTitle: "RIP basic timer drift detected",
			readDriftDetail: func(client.RIPTimers, client.RIPTimers) string {
				return "actual timer values differ from the managed values"
			},
			deleteDriftDetail: func(client.RIPTimers, client.RIPTimers) string { return "refusing to remove changed timer values" },
			removeSetting:     "remove RIP basic timers",
		},
	)
}

func (r *ripTimersResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripTimersResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessSettingResource(
		ctx, req, resp, r.client,
		func(state ripTimersModel) (client.RIPTimers, error) {
			return ripTimersSetting(state), nil
		},
		func(setting client.RIPTimers) error { return setting.Validate() },
		(*client.Switch).RIPTimersState,
		func(sw *client.Switch, setting client.RIPTimers, present bool) error {
			return sw.SetRIPTimers(setting, present)
		},
		"invalid RIP basic timer state",
		ripProcessSettingReadMessages[client.RIPTimers]{
			readSetting: "read RIP basic timers",
			driftTitle:  "RIP basic timer drift detected",
			deleteDriftDetail: func(client.RIPTimers, client.RIPTimers) string {
				return "refusing to remove changed timer values"
			},
			removeSetting: "remove RIP basic timers",
		},
	)
}

func ripTimersSetting(model ripTimersModel) client.RIPTimers {
	return client.RIPTimers{
		Update: int(model.Update.ValueInt64()), Timeout: int(model.Timeout.ValueInt64()), Garbage: int(model.Garbage.ValueInt64()),
	}
}
