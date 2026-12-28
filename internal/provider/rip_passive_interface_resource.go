package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripPassiveInterfaceModel struct {
	Interface types.String `tfsdk:"interface"`
}

func NewRIPPassiveInterfaceResource() resource.Resource { return newRIPPassiveInterfaceResource() }

func newRIPPassiveInterfaceResource() *ripStringSettingResource[ripPassiveInterfaceModel] {
	return newRIPStringReferenceResource(
		"passive_interface",
		"Manages the exact tested RIP passive-interface statement for `Vlan1`. The RIP process must be managed separately. The tested empty-process lifecycle does not establish support for other interfaces.",
		"interface", "Import ID must be the exact tested interface `Vlan1`.",
		"RIP passive interface", "Import the existing statement instead of taking it over.",
		func(model *ripPassiveInterfaceModel) string { return model.Interface.ValueString() },
		func(value string) error {
			return (client.RIPPassiveInterface{Interface: value}).Validate()
		},
		func(sw *client.Switch, value string) (bool, bool, error) {
			return sw.RIPPassiveInterfaceState(value)
		},
		func(sw *client.Switch, value string, present bool) error {
			return sw.SetRIPPassiveInterface(client.RIPPassiveInterface{Interface: value}, present)
		},
	)
}
