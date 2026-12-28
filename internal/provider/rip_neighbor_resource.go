package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripNeighborModel struct {
	Address types.String `tfsdk:"address"`
}

func NewRIPNeighborResource() resource.Resource { return newRIPNeighborResource() }

func newRIPNeighborResource() *ripStringSettingResource[ripNeighborModel] {
	return newRIPStringReferenceResource(
		"neighbor",
		"Manages one exact IPv4 neighbor statement in an existing RIP process. This can cause RIP updates to be sent to the configured peer; review the target before applying.",
		"address", "Import ID must be one canonical IPv4 address, for example `192.0.2.1`.",
		"RIP neighbor", "Import the existing neighbor statement instead of taking it over.",
		func(model *ripNeighborModel) string { return model.Address.ValueString() },
		func(value string) error {
			return (client.RIPNeighbor{Address: value}).Validate()
		},
		func(sw *client.Switch, value string) (bool, bool, error) {
			return sw.RIPNeighborState(value)
		},
		func(sw *client.Switch, value string, present bool) error {
			return sw.SetRIPNeighbor(client.RIPNeighbor{Address: value}, present)
		},
	)
}
