package provider

import (
	"context"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
)

func inspectRIPProcessReference(
	ctx context.Context,
	configuredClient *client.Client,
	state func(*client.Switch) (processExists, present bool, err error),
	deleting bool,
	removeResource func(),
	remove func(*client.Switch) error,
	addError func(string, string),
	readSetting string,
	removeSetting string,
) (present, valid bool) {
	c, err := connectRIPClient(ctx, configuredClient)
	if err != nil {
		addError("connect to switch", err.Error())
		return false, false
	}
	defer c.Close()

	processExists, present, err := state(c.Switch())
	if err != nil {
		addError(readSetting, err.Error())
		return false, false
	}
	if !processExists || !present {
		if !deleting && removeResource != nil {
			removeResource()
		}
		return false, true
	}
	if deleting {
		if err := remove(c.Switch()); err != nil {
			addError(removeSetting, err.Error())
			return true, false
		}
	}
	return true, true
}

func readRIPProcessReferenceResource[M any, T any](
	ctx context.Context,
	req resource.ReadRequest,
	resp *resource.ReadResponse,
	configuredClient *client.Client,
	settingFromModel func(M) (T, error),
	state func(*client.Switch, T) (processExists, present bool, err error),
	invalidStateTitle, readSetting string,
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
	present, valid := inspectRIPProcessReference(
		ctx, configuredClient,
		func(sw *client.Switch) (bool, bool, error) { return state(sw, setting) },
		false,
		func() { resp.State.RemoveResource(ctx) }, nil,
		resp.Diagnostics.AddError, readSetting, "",
	)
	if present && valid && !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &model)...)
	}
}

func deleteRIPProcessReferenceResource[M any, T any](
	ctx context.Context,
	req resource.DeleteRequest,
	resp *resource.DeleteResponse,
	configuredClient *client.Client,
	settingFromModel func(M) (T, error),
	state func(*client.Switch, T) (processExists, present bool, err error),
	remove func(*client.Switch, T) error,
	invalidStateTitle, readSetting, removeSetting string,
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
	inspectRIPProcessReference(
		ctx, configuredClient,
		func(sw *client.Switch) (bool, bool, error) { return state(sw, setting) },
		true, nil,
		func(sw *client.Switch) error { return remove(sw, setting) },
		resp.Diagnostics.AddError, readSetting, removeSetting,
	)
}

func importRIPDirectionalReference(
	ctx context.Context,
	req resource.ImportStateRequest,
	resp *resource.ImportStateResponse,
	identifierAttribute, idDescription string,
	parse func([]string) (identifier, direction, iface string, err error),
) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 2 && len(parts) != 3 {
		resp.Diagnostics.AddError("invalid import ID", idDescription)
		return
	}
	identifier, direction, iface, err := parse(parts)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root(identifierAttribute), identifier)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("direction"), direction)...)
	if iface != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("interface"), iface)...)
	}
}
