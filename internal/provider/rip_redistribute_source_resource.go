package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripRedistributeSourceResource{}
var _ resource.ResourceWithImportState = &ripRedistributeSourceResource{}

type ripRedistributeSourceResource struct {
	client *client.Client
	source string
}

type ripRedistributeSourceModel struct {
	ID     types.String `tfsdk:"id"`
	Metric types.Int64  `tfsdk:"metric"`
}

func newRIPRedistributeSourceResource(source string) resource.Resource {
	return &ripRedistributeSourceResource{source: source}
}

func (r *ripRedistributeSourceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_redistribute_" + r.source
}

func (r *ripRedistributeSourceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: fmt.Sprintf("Redistributes %s routes into RIP. Requires an existing `rtl930x_rip_process`. This setting can advertise %s routes when RIP is enabled on interfaces; review the routing impact before applying.", r.source, r.source),
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{Computed: true},
			"metric": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: fmt.Sprintf("Optional redistribution metric (0–16). The firmware removes metric-bearing %s redistribution with the source-level inverse, so this resource must be the sole owner of the %s redistribution statement.", r.source, r.source),
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripRedistributeSourceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripRedistributeSourceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	metric, err := parseRIPRedistributionSourceImportID(req.ID, r.source)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), r.source)...)
	if metric == nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("metric"), types.Int64Null())...)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("metric"), int64(*metric))...)
}

func parseRIPRedistributionSourceImportID(id, source string) (*int, error) {
	if id == source {
		return nil, nil
	}
	parts := strings.Split(id, "|")
	if len(parts) != 3 || parts[0] != source || parts[1] != "metric" {
		return nil, fmt.Errorf("import ID must be `%s` or `%s|metric|0..16`", source, source)
	}
	metric, err := strconv.Atoi(parts[2])
	if err != nil || metric < 0 || metric > 16 {
		return nil, fmt.Errorf("%s metric import ID must use a decimal value from 0 through 16", source)
	}
	return &metric, nil
}

func ripRedistributionSourceSetting(model ripRedistributeSourceModel, source string) (client.RIPRedistribution, error) {
	setting := client.RIPRedistribution{Source: source}
	if model.Metric.IsUnknown() {
		return client.RIPRedistribution{}, fmt.Errorf("metric must be known")
	}
	if !model.Metric.IsNull() {
		metricValue := model.Metric.ValueInt64()
		if metricValue < 0 || metricValue > 16 {
			return client.RIPRedistribution{}, fmt.Errorf("%s redistribution metric must be between 0 and 16", source)
		}
		metric := int(metricValue)
		setting.Metric = &metric
	}
	if err := setting.Validate(); err != nil {
		return client.RIPRedistribution{}, err
	}
	return setting, nil
}

func (r *ripRedistributeSourceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripRedistributeSourceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := ripRedistributionSourceSetting(plan, r.source)
	if err != nil {
		resp.Diagnostics.AddError("invalid "+r.source+" redistribution", err.Error())
		return
	}
	plan.ID = types.StringValue(r.source)
	createRIPProcessSetting(
		ctx, r.client, setting, &plan,
		func(sw *client.Switch) (bool, bool, error) {
			processExists, configured, err := sw.RIPRedistributionState(setting)
			return processExists, configured, err
		},
		func(sw *client.Switch, setting client.RIPRedistribution, present bool) error {
			return sw.SetRIPRedistribution(setting, present)
		},
		resp,
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP " + r.source + " redistribution",
			configuredTitle:  "RIP " + r.source + " redistribution already exists",
			configuredDetail: "Import the existing setting instead of taking it over.",
			createSetting:    "enable RIP " + r.source + " redistribution",
		},
	)
}

func (r *ripRedistributeSourceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessReferenceResource(
		ctx, req, resp, r.client,
		func(model ripRedistributeSourceModel) (client.RIPRedistribution, error) {
			return ripRedistributionSourceSetting(model, r.source)
		},
		func(sw *client.Switch, setting client.RIPRedistribution) (bool, bool, error) {
			return sw.RIPRedistributionState(setting)
		},
		"invalid "+r.source+" redistribution state", "read RIP "+r.source+" redistribution",
	)
}

func (r *ripRedistributeSourceResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripRedistributeSourceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessReferenceResource(
		ctx, req, resp, r.client,
		func(model ripRedistributeSourceModel) (client.RIPRedistribution, error) {
			return ripRedistributionSourceSetting(model, r.source)
		},
		func(sw *client.Switch, setting client.RIPRedistribution) (bool, bool, error) {
			return sw.RIPRedistributionState(setting)
		},
		func(sw *client.Switch, setting client.RIPRedistribution) error {
			return sw.SetRIPRedistribution(setting, false)
		},
		"invalid "+r.source+" redistribution state", "read RIP "+r.source+" redistribution", "disable RIP "+r.source+" redistribution",
	)
}
