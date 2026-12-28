package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripNetworkModel struct {
	Prefix types.String `tfsdk:"prefix"`
}

func NewRIPNetworkResource() resource.Resource { return newRIPNetworkResource() }

func newRIPNetworkResource() *ripStringSettingResource[ripNetworkModel] {
	return newRIPStringReferenceResource(
		"network",
		"Manages one IPv4 prefix network statement in an existing RIP process. Declare `rtl930x_rip_process` separately and use `depends_on` so the process is created first and removed last. Interface-name network forms are not managed.",
		"prefix", "Import ID must be one canonical IPv4 prefix, for example `192.0.2.0/24`.",
		"RIP network", "Import the existing network statement instead of taking it over.",
		func(model *ripNetworkModel) string { return model.Prefix.ValueString() },
		func(value string) error {
			return (client.RIPNetworkStatement{Prefix: value}).Validate()
		},
		func(sw *client.Switch, value string) (bool, bool, error) {
			return sw.RIPNetworkState(value)
		},
		func(sw *client.Switch, value string, present bool) error {
			return sw.SetRIPNetwork(client.RIPNetworkStatement{Prefix: value}, present)
		},
	)
}
