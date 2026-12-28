package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripRouteModel struct {
	Prefix types.String `tfsdk:"prefix"`
}

// NewRIPRouteResource manages the confirmed debugging-purpose route advertisement form.
func NewRIPRouteResource() resource.Resource { return newRIPRouteResource() }

func newRIPRouteResource() *ripStringSettingResource[ripRouteModel] {
	return newRIPStringReferenceResource(
		"route",
		"Manages one firmware-tested debugging-purpose RIP route advertisement in an existing RIP process. This can advertise the configured prefix to RIP peers; use only when that effect is intentional. Declare `rtl930x_rip_process` separately and use `depends_on` so the process is created first and removed last.",
		"prefix", "Import ID must be one canonical IPv4 prefix, for example `192.0.2.0/24`.",
		"RIP route advertisement", "Import the existing exact route statement instead of taking it over.",
		func(model *ripRouteModel) string { return model.Prefix.ValueString() },
		func(value string) error {
			return (client.RIPStaticAdvertisement{Prefix: value}).Validate()
		},
		func(sw *client.Switch, value string) (bool, bool, error) {
			return sw.RIPStaticAdvertisementState(value)
		},
		func(sw *client.Switch, value string, present bool) error {
			return sw.SetRIPStaticAdvertisement(client.RIPStaticAdvertisement{Prefix: value}, present)
		},
	)
}
