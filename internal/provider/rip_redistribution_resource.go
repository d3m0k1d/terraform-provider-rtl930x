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
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripRedistributionResource{}
var _ resource.ResourceWithImportState = &ripRedistributionResource{}

type ripRedistributionResource struct{ client *client.Client }

type ripRedistributionModel struct {
	Source    types.String `tfsdk:"source"`
	ProcessID types.Int64  `tfsdk:"process_id"`
	Metric    types.Int64  `tfsdk:"metric"`
}

func NewRIPRedistributionResource() resource.Resource {
	return &ripRedistributionResource{}
}

func (r *ripRedistributionResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_redistribution"
}

func (r *ripRedistributionResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Redistributes one exact RIP source: `bgp`, `kernel`, `isis`, or one OSPF process. Requires an existing `rtl930x_rip_process`. This setting can advertise routes when RIP is enabled on interfaces. Metric is supported; route-map options are not.",
		Attributes: map[string]schema.Attribute{
			"source": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Exact source to redistribute: `bgp`, `kernel`, `isis`, or `ospf`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"process_id": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "OSPF process ID (1–65535); required only when `source` is `ospf`.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"metric": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Optional redistribution metric (0–16). Firmware removes metric-bearing forms using the source-level inverse, so this resource must be the sole owner of its source.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripRedistributionResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripRedistributionResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	source, processID, metric, err := parseRIPRedistributionImportID(req.ID)
	if err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("source"), source)...)
	if processID == 0 {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("process_id"), types.Int64Null())...)
	} else {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("process_id"), int64(processID))...)
	}
	if metric == nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("metric"), types.Int64Null())...)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("metric"), int64(*metric))...)
}

func parseRIPRedistributionImportID(id string) (string, int, *int, error) {
	parts := strings.Split(id, "|")
	if len(parts) == 1 {
		source := parts[0]
		setting := client.RIPRedistribution{Source: source}
		if err := setting.Validate(); err != nil || (source != "bgp" && source != "kernel" && source != "isis") {
			return "", 0, nil, fmt.Errorf("import ID must be `bgp`, `kernel`, `isis`, `source|metric|VALUE`, `ospf|PROCESS_ID`, or `ospf|PROCESS_ID|metric|VALUE`")
		}
		return source, 0, nil, nil
	}
	if len(parts) == 3 && parts[1] == "metric" {
		source := parts[0]
		if source != "bgp" && source != "kernel" && source != "isis" {
			return "", 0, nil, fmt.Errorf("non-OSPF metric import ID must use bgp, kernel, or isis")
		}
		metric, err := strconv.Atoi(parts[2])
		setting := client.RIPRedistribution{Source: source, Metric: &metric}
		if err != nil || setting.Validate() != nil {
			return "", 0, nil, fmt.Errorf("redistribution metric import ID must use a decimal value from 0 through 16")
		}
		return source, 0, &metric, nil
	}
	if (len(parts) != 2 && len(parts) != 4) || parts[0] != "ospf" {
		return "", 0, nil, fmt.Errorf("import ID must be `ospf|PROCESS_ID` or `ospf|PROCESS_ID|metric|VALUE` for OSPF")
	}
	processID, err := strconv.Atoi(parts[1])
	setting := client.RIPRedistribution{Source: "ospf", ProcessID: processID}
	if err != nil || setting.Validate() != nil {
		return "", 0, nil, fmt.Errorf("OSPF import ID must use process ID 1–65535")
	}
	if len(parts) == 2 {
		return "ospf", processID, nil, nil
	}
	if parts[2] != "metric" {
		return "", 0, nil, fmt.Errorf("OSPF metric import ID must use `ospf|PROCESS_ID|metric|VALUE`")
	}
	metric, err := strconv.Atoi(parts[3])
	setting.Metric = &metric
	if err != nil || setting.Validate() != nil {
		return "", 0, nil, fmt.Errorf("OSPF metric import ID must use a decimal value from 0 through 16")
	}
	return "ospf", processID, &metric, nil
}

func (r *ripRedistributionResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	createRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripRedistributionSetting,
		func(sw *client.Switch, setting client.RIPRedistribution) (bool, bool, error) {
			return sw.RIPRedistributionState(setting)
		},
		func(sw *client.Switch, setting client.RIPRedistribution, present bool) error {
			return sw.SetRIPRedistribution(setting, present)
		},
		"invalid RIP redistribution",
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP redistribution",
			configuredTitle:  "RIP redistribution already exists",
			configuredDetail: "Import the existing exact setting instead of taking it over.",
			createSetting:    "create RIP redistribution",
		},
	)
}

func (r *ripRedistributionResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripRedistributionSetting,
		func(sw *client.Switch, setting client.RIPRedistribution) (bool, bool, error) {
			return sw.RIPRedistributionState(setting)
		},
		"invalid RIP redistribution state", "read RIP redistribution",
	)
}

func ripRedistributionSetting(model ripRedistributionModel) (client.RIPRedistribution, error) {
	if model.ProcessID.IsUnknown() {
		return client.RIPRedistribution{}, fmt.Errorf("process_id must be known")
	}
	setting := client.RIPRedistribution{Source: model.Source.ValueString()}
	if setting.Source != "bgp" && setting.Source != "kernel" && setting.Source != "isis" && setting.Source != "ospf" {
		return client.RIPRedistribution{}, fmt.Errorf("unsupported RIP redistribution source")
	}
	if model.Source.ValueString() == "ospf" {
		if model.ProcessID.IsNull() {
			return client.RIPRedistribution{}, fmt.Errorf("process_id is required when source is ospf")
		}
		pid := model.ProcessID.ValueInt64()
		if pid < 1 || pid > 65535 {
			return client.RIPRedistribution{}, fmt.Errorf("OSPF process_id must be between 1 and 65535")
		}
		setting.ProcessID = int(pid)
	} else if !model.ProcessID.IsNull() && !model.ProcessID.IsUnknown() {
		return client.RIPRedistribution{}, fmt.Errorf("process_id is only valid when source is ospf")
	}
	if model.Metric.IsUnknown() {
		return client.RIPRedistribution{}, fmt.Errorf("metric must be known")
	}
	if !model.Metric.IsNull() {
		metric := model.Metric.ValueInt64()
		if metric < 0 || metric > 16 {
			return client.RIPRedistribution{}, fmt.Errorf("redistribution metric must be between 0 and 16")
		}
		metricValue := int(metric)
		setting.Metric = &metricValue
	}
	if err := setting.Validate(); err != nil {
		return client.RIPRedistribution{}, err
	}
	return setting, nil
}

func (r *ripRedistributionResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripRedistributionResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripRedistributionSetting,
		func(sw *client.Switch, setting client.RIPRedistribution) (bool, bool, error) {
			return sw.RIPRedistributionState(setting)
		},
		func(sw *client.Switch, setting client.RIPRedistribution) error {
			return sw.SetRIPRedistribution(setting, false)
		},
		"invalid RIP redistribution state", "read RIP redistribution", "remove RIP redistribution",
	)
}
