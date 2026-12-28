package provider

import (
	"context"
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripDistributePrefixListResource{}
var _ resource.ResourceWithImportState = &ripDistributePrefixListResource{}

type ripDistributePrefixListResource struct{ client *client.Client }

type ripDistributePrefixListModel struct {
	PrefixList types.String `tfsdk:"prefix_list"`
	Direction  types.String `tfsdk:"direction"`
	Interface  types.String `tfsdk:"interface"`
}

func NewRIPDistributePrefixListResource() resource.Resource {
	return &ripDistributePrefixListResource{}
}

func (r *ripDistributePrefixListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_distribute_prefix_list"
}

func (r *ripDistributePrefixListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one process-level or exact lifecycle-tested `Vlan1` RIP distribute-list reference to an externally managed prefix list. The RIP process must already exist. This resource does not create, inspect, or verify the referenced prefix list; other interface scopes are not managed.",
		Attributes: map[string]schema.Attribute{
			"prefix_list": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of an externally managed prefix list. Its existence and contents are not checked.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"direction": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Filter direction: `in` or `out`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"interface": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional interface scope. Only the exact lifecycle-tested `Vlan1` form is supported; omit for process-level reference.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripDistributePrefixListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripDistributePrefixListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importRIPDirectionalReference(
		ctx, req, resp, "prefix_list",
		"Import ID must be `PREFIX_LIST|in`, `PREFIX_LIST|out`, or append `|Vlan1` for the tested interface scope.",
		func(parts []string) (string, string, string, error) {
			setting := client.RIPDistributePrefixList{PrefixList: parts[0], Direction: parts[1]}
			if len(parts) == 3 {
				setting.Interface = parts[2]
			}
			return setting.PrefixList, setting.Direction, setting.Interface, setting.Validate()
		},
	)
}

func (r *ripDistributePrefixListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	createRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripDistributePrefixListSetting,
		func(sw *client.Switch, setting client.RIPDistributePrefixList) (bool, bool, error) {
			return sw.RIPDistributePrefixListState(setting)
		},
		func(sw *client.Switch, setting client.RIPDistributePrefixList, present bool) error {
			return sw.SetRIPDistributePrefixList(setting, present)
		},
		"invalid RIP prefix-list reference",
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP prefix-list reference",
			configuredTitle:  "RIP prefix-list reference already exists",
			configuredDetail: "Import the exact existing statement instead of taking it over.",
			createSetting:    "create RIP prefix-list reference",
		},
	)
}

func (r *ripDistributePrefixListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripDistributePrefixListSetting,
		func(sw *client.Switch, setting client.RIPDistributePrefixList) (bool, bool, error) {
			return sw.RIPDistributePrefixListState(setting)
		},
		"invalid RIP prefix-list state", "read RIP prefix-list reference",
	)
}

func (r *ripDistributePrefixListResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripDistributePrefixListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessReferenceResource(
		ctx, req, resp, r.client, ripDistributePrefixListSetting,
		func(sw *client.Switch, setting client.RIPDistributePrefixList) (bool, bool, error) {
			return sw.RIPDistributePrefixListState(setting)
		},
		func(sw *client.Switch, setting client.RIPDistributePrefixList) error {
			return sw.SetRIPDistributePrefixList(setting, false)
		},
		"invalid RIP prefix-list state", "read RIP prefix-list reference", "delete RIP prefix-list reference",
	)
}

func ripDistributePrefixListSetting(model ripDistributePrefixListModel) (client.RIPDistributePrefixList, error) {
	setting := client.RIPDistributePrefixList{PrefixList: model.PrefixList.ValueString(), Direction: model.Direction.ValueString(), Interface: model.Interface.ValueString()}
	if err := setting.Validate(); err != nil {
		return client.RIPDistributePrefixList{}, fmt.Errorf("invalid prefix-list reference: %w", err)
	}
	return setting, nil
}
