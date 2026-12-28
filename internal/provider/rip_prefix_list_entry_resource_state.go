package provider

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripPrefixListEntryModel struct {
	Name           types.String `tfsdk:"name"`
	Prefix         types.String `tfsdk:"prefix"`
	Action         types.String `tfsdk:"action"`
	Sequence       types.Int64  `tfsdk:"sequence"`
	Modifier       types.String `tfsdk:"modifier"`
	ModifierLength types.Int64  `tfsdk:"modifier_length"`
	LeLength       types.Int64  `tfsdk:"le_length"`
}

func (r *ripPrefixListEntryResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 2 && len(parts) != 3 && len(parts) != 5 && len(parts) != 7 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be `NAME|PREFIX`, `NAME|PREFIX|deny`, a single modifier form, `NAME|PREFIX|permit|seq|10`, or `NAME|PREFIX|permit|ge|25|le|28`.")
		return
	}
	entry := client.RIPPrefixListEntry{Name: parts[0], Prefix: parts[1]}
	if len(parts) == 3 {
		entry.Action = parts[2]
	}
	if len(parts) == 5 {
		if parts[3] == "seq" {
			sequence, err := strconv.Atoi(parts[4])
			if err != nil {
				resp.Diagnostics.AddError("invalid import ID", "Sequence must be a supported integer.")
				return
			}
			entry.Action = parts[2]
			entry.Sequence = &sequence
		} else {
			entry.Action = parts[2]
			length, err := strconv.Atoi(parts[4])
			if err != nil {
				resp.Diagnostics.AddError("invalid import ID", "Modifier length must be a supported integer.")
				return
			}
			switch parts[3] {
			case "ge":
				entry.Ge = &length
			case "le":
				entry.Le = &length
			default:
				resp.Diagnostics.AddError("invalid import ID", "Modifier must be `ge` or `le`.")
				return
			}
		}
	}
	if len(parts) == 7 {
		if parts[2] != "permit" || parts[3] != "ge" || parts[4] != "25" || parts[5] != "le" || parts[6] != "28" {
			resp.Diagnostics.AddError("invalid import ID", "Combined modifier import supports only `permit|ge|25|le|28`.")
			return
		}
		ge, le := 25, 28
		entry.Action, entry.Ge, entry.Le = "permit", &ge, &le
	}
	if err := entry.Validate(); err != nil {
		resp.Diagnostics.AddError("invalid import ID", err.Error())
		return
	}
	if entry.Sequence != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("sequence"), int64(*entry.Sequence))...)
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("name"), entry.Name)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("prefix"), entry.Prefix)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("action"), entry.Action)...)
	if entry.Ge != nil {
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("modifier"), "ge")...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("modifier_length"), int64(*entry.Ge))...)
	}
	if entry.Le != nil {
		if entry.Ge != nil {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("le_length"), int64(*entry.Le))...)
		} else {
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("modifier"), "le")...)
			resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("modifier_length"), int64(*entry.Le))...)
		}
	}
}

func ripPrefixListEntrySetting(model ripPrefixListEntryModel) (client.RIPPrefixListEntry, error) {
	entry := client.RIPPrefixListEntry{Name: model.Name.ValueString(), Prefix: model.Prefix.ValueString(), Action: model.Action.ValueString()}
	if !model.Sequence.IsNull() {
		sequence := int(model.Sequence.ValueInt64())
		entry.Sequence = &sequence
	}
	if model.Modifier.IsNull() != model.ModifierLength.IsNull() {
		return client.RIPPrefixListEntry{}, fmt.Errorf("modifier and modifier_length must be set together")
	}
	if !model.Modifier.IsNull() {
		length := int(model.ModifierLength.ValueInt64())
		switch model.Modifier.ValueString() {
		case "ge":
			entry.Ge = &length
		case "le":
			entry.Le = &length
		default:
			return client.RIPPrefixListEntry{}, fmt.Errorf("modifier must be ge or le")
		}
	}
	if !model.LeLength.IsNull() {
		if entry.Ge == nil {
			return client.RIPPrefixListEntry{}, fmt.Errorf("le_length is supported only with modifier = ge")
		}
		length := int(model.LeLength.ValueInt64())
		entry.Le = &length
	}
	if err := entry.Validate(); err != nil {
		return client.RIPPrefixListEntry{}, fmt.Errorf("invalid prefix-list entry: %w", err)
	}
	return entry, nil
}
