package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripNetworkInterfaceModel struct {
	Interface types.String `tfsdk:"interface"`
}

func NewRIPNetworkInterfaceResource() resource.Resource {
	return newRIPNetworkInterfaceResource()
}

func newRIPNetworkInterfaceResource() *ripStringSettingResource[ripNetworkInterfaceModel] {
	return newRIPStringReferenceResource(
		"network_interface",
		"Manages the exact lifecycle-tested `network Vlan1` statement in an existing RIP process. This can change which connected routes RIP advertises.",
		"interface", "Import ID must be the exact tested interface name `Vlan1`.",
		"RIP network interface", "Import the existing Vlan1 network statement instead of taking it over.",
		func(model *ripNetworkInterfaceModel) string { return model.Interface.ValueString() },
		func(value string) error {
			return (client.RIPNetworkInterfaceStatement{Interface: value}).Validate()
		},
		func(sw *client.Switch, value string) (bool, bool, error) {
			return sw.RIPNetworkInterfaceState(value)
		},
		func(sw *client.Switch, value string, present bool) error {
			return sw.SetRIPNetworkInterface(client.RIPNetworkInterfaceStatement{Interface: value}, present)
		},
	)
}
