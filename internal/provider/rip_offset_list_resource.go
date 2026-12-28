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

var _ resource.Resource = &ripOffsetListResource{}
var _ resource.ResourceWithImportState = &ripOffsetListResource{}

type ripOffsetListResource struct{ client *client.Client }

type ripOffsetListModel struct {
	AccessList types.String `tfsdk:"access_list"`
	Direction  types.String `tfsdk:"direction"`
	Metric     types.Int64  `tfsdk:"metric"`
	Interface  types.String `tfsdk:"interface"`
}

func NewRIPOffsetListResource() resource.Resource { return &ripOffsetListResource{} }

func (r *ripOffsetListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_offset_list"
}

func (r *ripOffsetListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one RIP offset-list referencing an externally managed ACL, either process-wide or on the lifecycle-tested `Vlan1`. The RIP process must already exist. Other interface scopes are not managed; this resource does not create, change, or delete the referenced ACL.",
		Attributes: map[string]schema.Attribute{
			"access_list": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of an externally managed ACL. This resource does not check whether the ACL exists or inspect its rules.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"direction": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Offset direction: `in` or `out`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"metric": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Metric offset from 0 through 16.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"interface": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional interface scope. Only the exact tested `Vlan1` form is supported; omit this argument for a process-level reference.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripOffsetListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripOffsetListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 3 && len(parts) != 4 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be `ACCESS_LIST|DIRECTION|METRIC` or `ACCESS_LIST|DIRECTION|METRIC|Vlan1`.")
		return
	}
	metric, err := strconv.Atoi(parts[2])
	setting := client.RIPOffsetList{AccessList: parts[0], Direction: parts[1], Metric: metric}
	if len(parts) == 4 {
		setting.Interface = parts[3]
	}
	if err != nil || setting.Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID requires a valid ACL name, direction in/out, and metric 0 through 16.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("access_list"), setting.AccessList)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("direction"), setting.Direction)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("metric"), int64(setting.Metric))...)
	if setting.Interface != "" {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("interface"), setting.Interface)...)
	}
}

func (r *ripOffsetListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	createRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripOffsetListSetting,
		func(sw *client.Switch, setting client.RIPOffsetList) (bool, bool, error) {
			return sw.RIPOffsetListState(setting)
		},
		func(sw *client.Switch, setting client.RIPOffsetList, present bool) error {
			return sw.SetRIPOffsetList(setting, present)
		},
		"invalid RIP offset-list",
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP offset-list",
			configuredTitle:  "RIP offset-list already exists",
			configuredDetail: "Import the exact existing statement instead of taking it over.",
			createSetting:    "create RIP offset-list",
		},
	)
}

func (r *ripOffsetListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripOffsetListSetting,
		func(sw *client.Switch, setting client.RIPOffsetList) (bool, bool, error) {
			return sw.RIPOffsetListState(setting)
		},
		"invalid RIP offset-list state", "read RIP offset-list",
	)
}

func (r *ripOffsetListResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripOffsetListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripOffsetListSetting,
		func(sw *client.Switch, setting client.RIPOffsetList) (bool, bool, error) {
			return sw.RIPOffsetListState(setting)
		},
		func(sw *client.Switch, setting client.RIPOffsetList) error {
			return sw.SetRIPOffsetList(setting, false)
		},
		"invalid RIP offset-list state", "read RIP offset-list", "delete RIP offset-list",
	)
}

func ripOffsetListSetting(model ripOffsetListModel) (client.RIPOffsetList, error) {
	if model.Metric.IsUnknown() {
		return client.RIPOffsetList{}, fmt.Errorf("metric must be known")
	}
	if model.Metric.IsNull() {
		return client.RIPOffsetList{}, fmt.Errorf("metric is required")
	}
	metric := model.Metric.ValueInt64()
	if metric < 0 || metric > 16 {
		return client.RIPOffsetList{}, fmt.Errorf("metric must be between 0 and 16")
	}
	setting := client.RIPOffsetList{
		AccessList: model.AccessList.ValueString(),
		Direction:  model.Direction.ValueString(),
		Metric:     int(metric),
		Interface:  model.Interface.ValueString(),
	}
	if err := setting.Validate(); err != nil {
		return client.RIPOffsetList{}, err
	}
	return setting, nil
}
