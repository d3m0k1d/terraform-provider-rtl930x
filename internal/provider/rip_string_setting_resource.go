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

type ripStringSettingResourceSpec[M any] struct {
	suffix               string
	description          string
	attributeName        string
	attributeDescription string
	importDetail         string
	invalidPlanTitle     string
	invalidStateTitle    string
	readSetting          string
	removeSetting        string
	createMessages       ripProcessSettingCreateMessages
	value                func(*M) string
	validate             func(string) error
	state                func(*client.Switch, string) (bool, bool, error)
	set                  func(*client.Switch, string, bool) error
}

type ripStringSettingResource[M any] struct {
	client *client.Client
	spec   ripStringSettingResourceSpec[M]
}

var (
	_ resource.Resource                = (*ripStringSettingResource[struct{}])(nil)
	_ resource.ResourceWithImportState = (*ripStringSettingResource[struct{}])(nil)
)

func (r *ripStringSettingResource[M]) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_" + r.spec.suffix
}

func (r *ripStringSettingResource[M]) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: r.spec.description,
		Attributes: map[string]schema.Attribute{
			r.spec.attributeName: schema.StringAttribute{
				Required:            true,
				MarkdownDescription: r.spec.attributeDescription,
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripStringSettingResource[M]) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripStringSettingResource[M]) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if strings.Contains(req.ID, "|") || r.spec.validate(req.ID) != nil {
		resp.Diagnostics.AddError("invalid import ID", r.spec.importDetail)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(r.spec.attributeName), types.StringValue(req.ID))...)
}

func (r *ripStringSettingResource[M]) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := r.spec.value(&plan)
	if err := r.spec.validate(value); err != nil {
		resp.Diagnostics.AddError(r.spec.invalidPlanTitle, err.Error())
		return
	}
	readState := func(sw *client.Switch) (bool, bool, error) {
		processExists, _, err := sw.RIPProcessState()
		if err != nil || !processExists {
			return processExists, false, err
		}
		_, configured, err := r.spec.state(sw, value)
		return processExists, configured, err
	}
	createRIPProcessSetting(ctx, r.client, value, plan, readState, r.spec.set, resp, r.spec.createMessages)
}

func (r *ripStringSettingResource[M]) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := r.spec.value(&state)
	if err := r.spec.validate(value); err != nil {
		resp.Diagnostics.AddError(r.spec.invalidStateTitle, err.Error())
		return
	}
	present, valid := inspectRIPProcessReference(
		ctx, r.client,
		func(sw *client.Switch) (bool, bool, error) { return r.spec.state(sw, value) },
		false,
		func() { resp.State.RemoveResource(ctx) },
		nil,
		resp.Diagnostics.AddError,
		r.spec.readSetting,
		r.spec.removeSetting,
	)
	if present && valid && !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
	}
}

func (r *ripStringSettingResource[M]) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripStringSettingResource[M]) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	value := r.spec.value(&state)
	if err := r.spec.validate(value); err != nil {
		resp.Diagnostics.AddError(r.spec.invalidStateTitle, err.Error())
		return
	}
	inspectRIPProcessReference(
		ctx, r.client,
		func(sw *client.Switch) (bool, bool, error) { return r.spec.state(sw, value) },
		true,
		nil,
		func(sw *client.Switch) error { return r.spec.set(sw, value, false) },
		resp.Diagnostics.AddError,
		r.spec.readSetting,
		r.spec.removeSetting,
	)
}

func newRIPStringSettingResource[M any](spec ripStringSettingResourceSpec[M]) *ripStringSettingResource[M] {
	return &ripStringSettingResource[M]{spec: spec}
}

func newRIPStringReferenceResource[M any](
	suffix, description, attributeName, importDetail, kind, configuredDetail string,
	value func(*M) string,
	validate func(string) error,
	state func(*client.Switch, string) (bool, bool, error),
	set func(*client.Switch, string, bool) error,
) *ripStringSettingResource[M] {
	return newRIPStringSettingResource(ripStringSettingResourceSpec[M]{
		suffix:            suffix,
		description:       description,
		attributeName:     attributeName,
		importDetail:      importDetail,
		invalidPlanTitle:  "invalid " + kind,
		invalidStateTitle: "invalid " + kind + " state",
		readSetting:       "read " + kind,
		removeSetting:     "delete " + kind,
		createMessages: ripProcessSettingCreateMessages{
			readSetting:      "read " + kind,
			configuredTitle:  kind + " already exists",
			configuredDetail: configuredDetail,
			createSetting:    "create " + kind,
		},
		value:    value,
		validate: validate,
		state:    state,
		set:      set,
	})
}
