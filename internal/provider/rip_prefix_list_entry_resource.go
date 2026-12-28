package provider

import (
	"context"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

var _ resource.Resource = &ripPrefixListEntryResource{}
var _ resource.ResourceWithImportState = &ripPrefixListEntryResource{}

type ripPrefixListEntryResource struct{ client *client.Client }

func NewRIPPrefixListEntryResource() resource.Resource { return &ripPrefixListEntryResource{} }

func (r *ripPrefixListEntryResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_prefix_list_entry"
}

func (r *ripPrefixListEntryResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one exact tested IPv4 prefix-list entry in a dedicated list. Firmware assigns sequence 5 when omitted. Verified forms include plain permit, plain deny, explicit sequences 10 and 20 on a plain permit /24 entry, permit with one `ge` or `le` modifier, deny with exact `ge 25` or `le 28`, and the exact combined permit form `ge 25 le 28` for `192.0.2.0/24`. The resource refuses takeover of any existing entry; other explicit sequences, combined modifiers, and deny modifiers are unsupported.",
		Attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required:      true,
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"prefix": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Canonical IPv4 prefix; when `sequence` is omitted, firmware assigns sequence 5.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"action": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "`permit` (default) or `deny`. Deny supports only exact `ge 25` or `le 28` qualifiers.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"sequence": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Optional sequence number; only `10` and `20` on a plain `permit` entry for `192.0.2.0/24` have exact lifecycle evidence. Omit for the firmware-assigned sequence 5 form.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"modifier": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Qualifier: permit supports tested `ge` or `le` values, including `ge 26`, `ge 28`, `ge 29`, `ge 30`, `ge 31`, `le 25`, `le 26`, and `le 27`; deny supports only `ge 25` or `le 28`. Use `ge` with `le_length = 28` only for the exact tested combined permit form.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"modifier_length": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Required with `modifier`; exact tested permit `ge` values are 25 through 31 or 32, permit `le` values are 24, 25, 26, 27, 28, or 32, and deny supports only `ge` 25 or `le` 28.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"le_length": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Additional upper bound, supported only with `modifier = \"ge\"` and `modifier_length = 25`, and only at value `28` (exact `ge 25 le 28` lifecycle-tested form).",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripPrefixListEntryResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripPrefixListEntryResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripPrefixListEntryModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	entry, err := ripPrefixListEntrySetting(plan)
	if err != nil {
		resp.Diagnostics.AddError("invalid prefix-list entry", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPPrefixListEntryState(entry)
	if err != nil {
		resp.Diagnostics.AddError("read prefix-list entry", err.Error())
		return
	}
	if configured {
		resp.Diagnostics.AddError("prefix-list entry already exists", "Use a dedicated unused prefix-list name; existing entries are not taken over.")
		return
	}
	if err := c.Switch().SetRIPPrefixListEntry(entry, true); err != nil {
		resp.Diagnostics.AddError("create prefix-list entry", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ripPrefixListEntryResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripPrefixListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	entry, err := ripPrefixListEntrySetting(state)
	if err != nil {
		resp.Diagnostics.AddError("invalid prefix-list state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	configured, err := c.Switch().RIPPrefixListEntryState(entry)
	if err != nil {
		resp.Diagnostics.AddError("read prefix-list entry", err.Error())
		return
	}
	if !configured {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ripPrefixListEntryResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripPrefixListEntryResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ripPrefixListEntryModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	entry, err := ripPrefixListEntrySetting(state)
	if err != nil {
		resp.Diagnostics.AddError("invalid prefix-list state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	if err := c.Switch().SetRIPPrefixListEntry(entry, false); err != nil {
		resp.Diagnostics.AddError("delete prefix-list entry", err.Error())
	}
}
