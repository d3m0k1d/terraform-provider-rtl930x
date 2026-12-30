package provider

import (
	"context"
	"strconv"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ resource.Resource = (*radiusServerDeadTimeResource)(nil)
var _ resource.ResourceWithImportState = (*radiusServerDeadTimeResource)(nil)

type radiusServerDeadTimeResource struct{ client *client.Client }

type radiusServerDeadTimeModel struct {
	Minutes types.Int64 `tfsdk:"minutes"`
}

// NewRADIUSServerDeadTimeResource manages the exact lifecycle-verified RADIUS dead-time.
func NewRADIUSServerDeadTimeResource() resource.Resource {
	return &radiusServerDeadTimeResource{}
}

func (r *radiusServerDeadTimeResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_radius_server_dead_time"
}

func (r *radiusServerDeadTimeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the exact lifecycle-verified global RADIUS server dead-time. Only 1 minute has exact readback and inverse evidence; this resource does not configure hosts, secrets, or 802.1X interfaces.",
		Attributes: map[string]schema.Attribute{
			"minutes": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Dead-time in minutes. Only the lifecycle-verified value `1` is supported.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *radiusServerDeadTimeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *radiusServerDeadTimeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	minutes, err := strconv.Atoi(req.ID)
	if err != nil || (client.RADIUSServerDeadTime{Minutes: minutes}).Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be the exact lifecycle-verified dead-time `1`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("minutes"), int64(minutes))...)
}

func (r *radiusServerDeadTimeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan radiusServerDeadTimeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerDeadTime{Minutes: int(plan.Minutes.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server dead-time", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerDeadTimeState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server dead-time", err.Error())
		return
	}
	if present {
		resp.Diagnostics.AddError("RADIUS server dead-time already exists", "Import the existing exact dead-time instead of taking it over.")
		return
	}
	if err := sw.Switch().SetRADIUSServerDeadTime(setting, true); err != nil {
		resp.Diagnostics.AddError("create RADIUS server dead-time", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *radiusServerDeadTimeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state radiusServerDeadTimeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerDeadTime{Minutes: int(state.Minutes.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server dead-time state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerDeadTimeState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server dead-time", err.Error())
		return
	}
	if !present {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *radiusServerDeadTimeResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *radiusServerDeadTimeResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state radiusServerDeadTimeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerDeadTime{Minutes: int(state.Minutes.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server dead-time state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerDeadTimeState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server dead-time", err.Error())
		return
	}
	if !present {
		return
	}
	if err := sw.Switch().SetRADIUSServerDeadTime(setting, false); err != nil {
		resp.Diagnostics.AddError("delete RADIUS server dead-time", err.Error())
	}
}
