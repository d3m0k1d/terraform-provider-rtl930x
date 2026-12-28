package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = &ripDistributeListResource{}
var _ resource.ResourceWithImportState = &ripDistributeListResource{}

type ripDistributeListResource struct{ client *client.Client }

type ripDistributeListModel struct {
	AccessList types.String `tfsdk:"access_list"`
	Direction  types.String `tfsdk:"direction"`
	Interface  types.String `tfsdk:"interface"`
}

func NewRIPDistributeListResource() resource.Resource { return &ripDistributeListResource{} }

func (r *ripDistributeListResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_distribute_list"
}

func (r *ripDistributeListResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one RIP distribute-list reference to an externally managed ACL, in or out, either process-wide or on the lifecycle-tested `Vlan1`. The RIP process must already exist. Prefix-list references and other interface-scoped forms are not managed; this resource does not create, change, or delete the referenced ACL.",
		Attributes: map[string]schema.Attribute{
			"access_list": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Name of an externally managed ACL. The name `prefix` is reserved for the separate prefix-list command branch.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"direction": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Filter direction: `in` or `out`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"interface": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Optional interface scope. Only the exact tested `Vlan1` form is supported; omit this argument for a process-level reference.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripDistributeListResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripDistributeListResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	importRIPDirectionalReference(
		ctx, req, resp, "access_list",
		"Import ID must be `ACCESS_LIST|DIRECTION` or `ACCESS_LIST|DIRECTION|Vlan1`.",
		func(parts []string) (string, string, string, error) {
			setting := client.RIPDistributeList{AccessList: parts[0], Direction: parts[1]}
			if len(parts) == 3 {
				setting.Interface = parts[2]
			}
			return setting.AccessList, setting.Direction, setting.Interface, setting.Validate()
		},
	)
}

func (r *ripDistributeListResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	createRIPProcessReferenceResource(
		ctx, req, resp, r.client,
		func(model ripDistributeListModel) (client.RIPDistributeList, error) {
			setting := ripDistributeListSetting(model)
			return setting, setting.Validate()
		},
		func(sw *client.Switch, setting client.RIPDistributeList) (bool, bool, error) {
			return sw.RIPDistributeListState(setting)
		},
		func(sw *client.Switch, setting client.RIPDistributeList, present bool) error {
			return sw.SetRIPDistributeList(setting, present)
		},
		"invalid RIP distribute-list",
		ripProcessSettingCreateMessages{
			readSetting:      "read RIP distribute-list",
			configuredTitle:  "RIP distribute-list already exists",
			configuredDetail: "Import the exact existing statement instead of taking it over.",
			createSetting:    "create RIP distribute-list",
		},
	)
}

func (r *ripDistributeListResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	readRIPProcessReferenceResource(
		ctx, req, resp, r.client,
		func(model ripDistributeListModel) (client.RIPDistributeList, error) {
			setting := ripDistributeListSetting(model)
			return setting, setting.Validate()
		},
		func(sw *client.Switch, setting client.RIPDistributeList) (bool, bool, error) {
			return sw.RIPDistributeListState(setting)
		},
		"invalid RIP distribute-list state", "read RIP distribute-list",
	)
}

func (r *ripDistributeListResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripDistributeListResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	deleteRIPProcessReferenceResource(
		ctx, req, resp, r.client,
		func(model ripDistributeListModel) (client.RIPDistributeList, error) {
			setting := ripDistributeListSetting(model)
			return setting, setting.Validate()
		},
		func(sw *client.Switch, setting client.RIPDistributeList) (bool, bool, error) {
			return sw.RIPDistributeListState(setting)
		},
		func(sw *client.Switch, setting client.RIPDistributeList) error {
			return sw.SetRIPDistributeList(setting, false)
		},
		"invalid RIP distribute-list state", "read RIP distribute-list", "delete RIP distribute-list",
	)
}

func ripDistributeListSetting(model ripDistributeListModel) client.RIPDistributeList {
	return client.RIPDistributeList{
		AccessList: model.AccessList.ValueString(),
		Direction:  model.Direction.ValueString(),
		Interface:  model.Interface.ValueString(),
	}
}
