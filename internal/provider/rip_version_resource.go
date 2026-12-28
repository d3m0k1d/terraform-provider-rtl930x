package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripVersionModel struct {
	Version types.Int64 `tfsdk:"version"`
}

type ripVersionResource = ripIntSettingResource[ripVersionModel]

func NewRIPVersionResource() resource.Resource {
	return newRIPVersionResource()
}

func newRIPVersionResource() *ripVersionResource {
	return newRIPIntSettingResource(
		"_rip_version",
		"Manages explicit RIP version 1. Version 2 is the firmware default and is omitted from running-config, so it cannot be independently read back or managed safely.",
		"version", "Import ID must be `1` for the explicit RIP version supported by this resource.", "unsupported RIP version", "version", "version",
		func(model ripVersionModel) int64 {
			return model.Version.ValueInt64()
		},
		func(value int) error {
			return (client.RIPVersion{Version: value}).Validate()
		},
		(*client.Switch).RIPVersionState,
		func(sw *client.Switch, value int, present bool) error {
			return sw.SetRIPVersion(client.RIPVersion{Version: value}, present)
		},
	)
}
