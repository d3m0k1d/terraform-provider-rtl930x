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

var _ resource.Resource = (*radiusServerTimeoutResource)(nil)
var _ resource.ResourceWithImportState = (*radiusServerTimeoutResource)(nil)

type radiusServerTimeoutResource struct{ client *client.Client }

type radiusServerTimeoutModel struct {
	Seconds types.Int64 `tfsdk:"seconds"`
}

// NewRADIUSServerTimeoutResource manages the exact lifecycle-verified RADIUS timeout.
func NewRADIUSServerTimeoutResource() resource.Resource {
	return &radiusServerTimeoutResource{}
}

func (r *radiusServerTimeoutResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_radius_server_timeout"
}

func (r *radiusServerTimeoutResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages the exact lifecycle-verified global RADIUS server timeout. Only 2 seconds has exact readback and inverse evidence; this resource does not configure hosts, secrets, or 802.1X interfaces.",
		Attributes: map[string]schema.Attribute{
			"seconds": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Timeout in seconds. Only the lifecycle-verified value `2` is supported.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *radiusServerTimeoutResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *radiusServerTimeoutResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	seconds, err := strconv.Atoi(req.ID)
	if err != nil || (client.RADIUSServerTimeout{Seconds: seconds}).Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be the exact lifecycle-verified timeout `2`.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("seconds"), int64(seconds))...)
}

func (r *radiusServerTimeoutResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan radiusServerTimeoutModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerTimeout{Seconds: int(plan.Seconds.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server timeout", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerTimeoutState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server timeout", err.Error())
		return
	}
	if present {
		resp.Diagnostics.AddError("RADIUS server timeout already exists", "Import the existing exact timeout instead of taking it over.")
		return
	}
	if err := sw.Switch().SetRADIUSServerTimeout(setting, true); err != nil {
		resp.Diagnostics.AddError("create RADIUS server timeout", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *radiusServerTimeoutResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state radiusServerTimeoutModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerTimeout{Seconds: int(state.Seconds.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server timeout state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerTimeoutState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server timeout", err.Error())
		return
	}
	if !present {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *radiusServerTimeoutResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *radiusServerTimeoutResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state radiusServerTimeoutModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting := client.RADIUSServerTimeout{Seconds: int(state.Seconds.ValueInt64())}
	if err := setting.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid RADIUS server timeout state", err.Error())
		return
	}
	sw, done := radiusHostSwitch(ctx, r.client, resp.Diagnostics.AddError)
	if !done {
		return
	}
	defer sw.Close()
	present, err := sw.Switch().RADIUSServerTimeoutState()
	if err != nil {
		resp.Diagnostics.AddError("read RADIUS server timeout", err.Error())
		return
	}
	if !present {
		return
	}
	if err := sw.Switch().SetRADIUSServerTimeout(setting, false); err != nil {
		resp.Diagnostics.AddError("delete RADIUS server timeout", err.Error())
	}
}
