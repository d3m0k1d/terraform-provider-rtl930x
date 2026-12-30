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

var _ resource.Resource = (*radiusServerRetransmitResource)(nil)
var _ resource.ResourceWithImportState = (*radiusServerRetransmitResource)(nil)

type radiusServerRetransmitResource struct{ client *client.Client }

type radiusServerRetransmitModel struct {
	Count types.Int64 `tfsdk:"retransmit_count"`
}

// NewRADIUSServerRetransmitResource manages the exact lifecycle-verified RADIUS retransmit.
func NewRADIUSServerRetransmitResource() resource.Resource {
	return &radiusServerRetransmitResource{}
}

func (r *radiusServerRetransmitResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_radius_server_retransmit"
}

func (r *radiusServerRetransmitResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the exact lifecycle-verified global RADIUS server retransmit. Only 2 count has exact readback and inverse evidence; this resource does not configure hosts, secrets, or 802.1X interfaces.",
		Attributes: map[string]schema.Attribute{
			"retransmit_count": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Retransmit in count. Only the lifecycle-verified value `2` is supported.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *radiusServerRetransmitResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *radiusServerRetransmitResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	count, err := strconv.Atoi(req.ID)
	if err != nil || (client.RADIUSServerRetransmit{Count: count}).Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be the exact lifecycle-verified retransmit `2`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("retransmit_count"), int64(count))...)
}

func (r *radiusServerRetransmitResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan radiusServerRetransmitModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerRetransmit{Count: int(plan.Count.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server retransmit", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerRetransmitState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server retransmit", err.Error())
		return
	}
	if present {
		resp.Diagnostics.AddError("RADIUS server retransmit already exists", "Import the existing exact retransmit instead of taking it over.")
		return
	}
	if err := sw.Switch().SetRADIUSServerRetransmit(setting, true); err != nil {
		resp.Diagnostics.AddError("create RADIUS server retransmit", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *radiusServerRetransmitResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state radiusServerRetransmitModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerRetransmit{Count: int(state.Count.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server retransmit state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerRetransmitState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server retransmit", err.Error())
		return
	}
	if !present {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *radiusServerRetransmitResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *radiusServerRetransmitResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state radiusServerRetransmitModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerRetransmit{Count: int(state.Count.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server retransmit state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerRetransmitState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server retransmit", err.Error())
		return
	}
	if !present {
		return
	}
	if err := sw.Switch().SetRADIUSServerRetransmit(setting, false); err != nil {
		resp.Diagnostics.AddError("delete RADIUS server retransmit", err.Error())
	}
}
