package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

type ripProcessSettingCreateMessages struct {
	readSetting      string
	configuredTitle  string
	configuredDetail string
	createSetting    string
}

type ripProcessSettingReadMessages[T comparable] struct {
	readSetting       string
	driftTitle        string
	readDriftDetail   func(actual, managed T) string
	deleteDriftDetail func(actual, managed T) string
	removeSetting     string
}

func inspectRIPProcessSetting[T comparable](
	ctx context.Context,
	configuredClient *client.Client,
	setting T,
	deleting bool,
	readState func(*client.Switch) (processExists bool, actual T, configured bool, err error),
	remove func(*client.Switch) error,
	addError func(string, string),
	messages ripProcessSettingReadMessages[T],
) (present, valid bool) {
	c, err := connectRIPClient(ctx, configuredClient)
	if err != nil {
		addError("connect to switch", err.Error())
		return false, false
	}
	defer c.Close()

	processExists, actual, configured, err := readState(c.Switch())
	if err != nil {
		addError(messages.readSetting, err.Error())
		return false, false
	}
	if !processExists || !configured {
		return false, true
	}
	if actual != setting {
		detail := messages.readDriftDetail
		if deleting {
			detail = messages.deleteDriftDetail
		}
		addError(messages.driftTitle, detail(actual, setting))
		return false, false
	}
	if !deleting {
		return true, true
	}
	if err := remove(c.Switch()); err != nil {
		addError(messages.removeSetting, err.Error())
		return true, false
	}
	return true, true
}

func deleteRIPProcessSettingResource[M any, T comparable](
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
	configuredClient *client.Client,
	settingFromModel func(M) (T, error),
	validate func(T) error,
	readState func(*client.Switch) (bool, T, bool, error),
	set func(*client.Switch, T, bool) error,
	invalidStateTitle string,
	messages ripProcessSettingReadMessages[T],
) {
	var model M
	resp.Diagnostics.Append(req.State.Get(ctx, &model)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := settingFromModel(model)
	if err != nil {
		resp.Diagnostics.AddError(invalidStateTitle, err.Error())
		return
	}
	if err := validate(setting); err != nil {
		resp.Diagnostics.AddError(invalidStateTitle, err.Error())
		return
	}
	inspectRIPProcessSetting(
		ctx,
		configuredClient,
		setting,
		true,
		readState,
		func(sw *client.Switch) error { return set(sw, setting, false) },
		resp.Diagnostics.AddError,
		messages,
	)
}

func readRIPProcessSettingResource[M any, T comparable](
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
	configuredClient *client.Client,
	settingFromModel func(M) (T, error),
	validate func(T) error,
	readState func(*client.Switch) (bool, T, bool, error),
	invalidStateTitle string,
	messages ripProcessSettingReadMessages[T],
) {
	var state M
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := settingFromModel(state)
	if err != nil {
		resp.Diagnostics.AddError(invalidStateTitle, err.Error())
		return
	}
	if err := validate(setting); err != nil {
		resp.Diagnostics.AddError(invalidStateTitle, err.Error())
		return
	}
	present, valid := inspectRIPProcessSetting(
		ctx, configuredClient, setting, false, readState, nil,
		resp.Diagnostics.AddError, messages,
	)
	if !valid || !present {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func createRIPProcessSetting[T any, M any](
	ctx context.Context,
	configuredClient *client.Client,
	setting T,
	plan M,
	readState func(*client.Switch) (processExists, configured bool, err error),
	set func(*client.Switch, T, bool) error,
	resp *resource.CreateResponse,
	messages ripProcessSettingCreateMessages,
) {
	c, err := connectRIPClient(ctx, configuredClient)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	processExists, configured, err := readState(c.Switch())
	if err != nil {
		resp.Diagnostics.AddError(messages.readSetting, err.Error())
		return
	}
	if !processExists {
		resp.Diagnostics.AddError("RIP process is not configured", "Create `rtl930x_rip_process` first and make this resource depend on it.")
		return
	}
	if configured {
		resp.Diagnostics.AddError(messages.configuredTitle, messages.configuredDetail)
		return
	}
	if err := set(c.Switch(), setting, true); err != nil {
		resp.Diagnostics.AddError(messages.createSetting, err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func createRIPProcessReferenceResource[M any, T any](
	ctx context.Context,
	req resource.CreateRequest,
	resp *resource.CreateResponse,
	configuredClient *client.Client,
	settingFromModel func(M) (T, error),
	state func(*client.Switch, T) (processExists, configured bool, err error),
	set func(*client.Switch, T, bool) error,
	invalidPlanTitle string,
	messages ripProcessSettingCreateMessages,
) {
	var plan M
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := settingFromModel(plan)
	if err != nil {
		resp.Diagnostics.AddError(invalidPlanTitle, err.Error())
		return
	}
	createRIPProcessSetting(
		ctx, configuredClient, setting, &plan,
		func(sw *client.Switch) (bool, bool, error) { return state(sw, setting) },
		func(sw *client.Switch, value T, present bool) error { return set(sw, value, present) },
		resp, messages,
	)
}
