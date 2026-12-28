package provider

import (
	"context"
	"fmt"
	"strconv"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
)

type ripIntSettingResourceSpec[M any] struct {
	suffix            string
	description       string
	attributeName     string
	importDetail      string
	invalidPlanTitle  string
	invalidStateTitle string
	modelValue        func(M) int64
	validate          func(int) error
	readState         func(*client.Switch) (bool, int, bool, error)
	set               func(*client.Switch, int, bool) error
	createMessages    ripProcessSettingCreateMessages
	readMessages      ripProcessSettingReadMessages[int]
}

type ripIntSettingResource[M any] struct {
	client *client.Client
	spec   *ripIntSettingResourceSpec[M]
}

func (r *ripIntSettingResource[M]) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + r.spec.suffix
}

func (r *ripIntSettingResource[M]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: r.spec.description,
		Attributes: map[string]schema.Attribute{
			r.spec.attributeName: schema.Int64Attribute{
				Required: true,
				PlanModifiers: []planmodifier.Int64{
					int64planmodifier.RequiresReplace(),
				},
			},
		},
	}
}

func (r *ripIntSettingResource[M]) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripIntSettingResource[M]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	value, err := strconv.Atoi(req.ID)
	if err != nil || r.spec.validate(value) != nil {
		resp.Diagnostics.AddError("invalid import ID", r.spec.importDetail)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.spec.attributeName), int64(value))...)
}

func (r *ripIntSettingResource[M]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := int(r.spec.modelValue(plan))
	if err := r.spec.validate(value); err != nil {
		resp.Diagnostics.AddError(r.spec.invalidPlanTitle, err.Error())
		return
	}
	createRIPProcessSetting(
		ctx, r.client, value, plan,
		func(sw *client.Switch) (bool, bool, error) {
			processExists, _, configured, err := r.spec.readState(sw)
			return processExists, configured, err
		},
		r.spec.set, resp, r.spec.createMessages,
	)
}

func (r *ripIntSettingResource[M]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessSettingResource[
		M,
		int,
	](ctx, req, resp, r.client,
		func(model M) (int, error) { return int(r.spec.modelValue(model)), nil },
		r.spec.validate, r.spec.readState, r.spec.invalidStateTitle, r.spec.readMessages,
	)
}

func (r *ripIntSettingResource[M]) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripIntSettingResource[M]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessSettingResource[
		M,
		int,
	](ctx, req, resp, r.client,
		func(model M) (int, error) { return int(r.spec.modelValue(model)), nil },
		r.spec.validate, r.spec.readState, r.spec.set, r.spec.invalidStateTitle, r.spec.readMessages,
	)
}

var (
	_ resource.Resource                = (*ripIntSettingResource[struct{}])(nil)
	_ resource.ResourceWithImportState = (*ripIntSettingResource[struct{}])(nil)
)

func newRIPIntSettingResource[M any](
	suffix, description, attributeName, importDetail, invalidPlanTitle, settingName, valueName string,
	modelValue func(M) int64,
	validate func(int) error,
	readState func(*client.Switch) (bool, int, bool, error),
	set func(*client.Switch, int, bool) error,
) *ripIntSettingResource[M] {
	setting := "RIP " + settingName
	return &ripIntSettingResource[M]{spec: &ripIntSettingResourceSpec[M]{
		suffix:            suffix,
		description:       description,
		attributeName:     attributeName,
		importDetail:      importDetail,
		invalidPlanTitle:  invalidPlanTitle,
		invalidStateTitle: "invalid " + setting + " state",
		modelValue:        modelValue,
		validate:          validate,
		readState:         readState,
		set:               set,
		createMessages: ripProcessSettingCreateMessages{
			readSetting:      "read " + setting,
			configuredTitle:  setting + " already exists",
			configuredDetail: "Import the existing " + settingName + " instead of taking it over.",
			createSetting:    "create " + setting,
		},
		readMessages: ripProcessSettingReadMessages[int]{
			readSetting: "read " + setting,
			driftTitle:  setting + " drift detected",
			readDriftDetail: func(actual, managed int) string {
				return fmt.Sprintf("actual %s %d differs from managed %s %d", valueName, actual, valueName, managed)
			},
			deleteDriftDetail: func(_, _ int) string {
				return "refusing to remove a changed " + valueName
			},
			removeSetting: "remove " + setting,
		},
	}}
}
