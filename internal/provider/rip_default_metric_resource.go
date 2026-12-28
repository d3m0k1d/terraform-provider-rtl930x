package provider

import (
	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripDefaultMetricModel struct {
	Metric types.Int64 `tfsdk:"metric"`
}

type ripDefaultMetricResource = ripIntSettingResource[ripDefaultMetricModel]

func NewRIPDefaultMetricResource() resource.Resource {
	return newRIPDefaultMetricResource()
}

func newRIPDefaultMetricResource() *ripDefaultMetricResource {
	return newRIPIntSettingResource(
		"_rip_default_metric",
		"Manages the global RIP default metric (1–16) for redistributed routes. Requires an existing `rtl930x_rip_process`.",
		"metric", "Import ID must be an integer from 1 through 16.", "invalid RIP default metric", "default metric", "metric",
		func(model ripDefaultMetricModel) int64 {
			return model.Metric.ValueInt64()
		},
		func(value int) error {
			return (client.RIPDefaultMetric{Metric: value}).Validate()
		},
		(*client.Switch).RIPDefaultMetricState,
		func(sw *client.Switch, value int, present bool) error {
			return sw.SetRIPDefaultMetric(client.RIPDefaultMetric{Metric: value}, present)
		},
	)
}
