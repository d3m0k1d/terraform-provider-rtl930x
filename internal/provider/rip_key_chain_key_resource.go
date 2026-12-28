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

var _ resource.Resource = &ripKeyChainKeyResource{}
var _ resource.ResourceWithImportState = &ripKeyChainKeyResource{}

type ripKeyChainKeyResource struct{ client *client.Client }

type ripKeyChainKeyModel struct {
	KeyChain types.String `tfsdk:"key_chain"`
	KeyID    types.Int64  `tfsdk:"key_id"`
}

func NewRIPKeyChainKeyResource() resource.Resource { return &ripKeyChainKeyResource{} }

func (r *ripKeyChainKeyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rip_key_chain_key"
}

func (r *ripKeyChainKeyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Manages one empty key identifier in a dedicated RIP key chain. This resource does not set a key string or secret and refuses to take over any existing key chain or chain containing other configuration. It does not by itself enable RIP authentication.",
		Attributes: map[string]schema.Attribute{
			"key_chain": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Dedicated key-chain name. Existing chains are not taken over.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"key_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Empty key identifier from 0 through 2147483647. No key string is set.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
		},
	}
}

func (r *ripKeyChainKeyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if configured, ok := configureRIPResourceClient(req.ProviderData, resp); ok {
		r.client = configured
	}
}

func (r *ripKeyChainKeyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "|")
	if len(parts) != 2 {
		resp.Diagnostics.AddError("invalid import ID", "Import ID must be `KEY_CHAIN|KEY_ID`.")
		return
	}
	keyID, err := strconv.Atoi(parts[1])
	setting := client.RIPKeyChainKey{KeyChain: parts[0], KeyID: keyID}
	if err != nil || setting.Validate() != nil {
		resp.Diagnostics.AddError("invalid import ID", "Import ID requires a valid key-chain name and key ID from 0 through 2147483647.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key_chain"), setting.KeyChain)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key_id"), int64(setting.KeyID))...)
}

func (r *ripKeyChainKeyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ripKeyChainKeyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := ripKeyChainKeySetting(plan)
	if err != nil {
		resp.Diagnostics.AddError("invalid RIP key-chain key", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	chainExists, keyExists, err := c.Switch().RIPKeyChainKeyState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP key-chain state", err.Error())
		return
	}
	if chainExists || keyExists {
		resp.Diagnostics.AddError("RIP key chain already exists", "Use a dedicated unused key-chain name, or import the exact empty-key-ID chain if this resource should own it.")
		return
	}
	if err := c.Switch().SetRIPKeyChainKey(setting, true); err != nil {
		resp.Diagnostics.AddError("create empty RIP key ID", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ripKeyChainKeyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ripKeyChainKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := ripKeyChainKeySetting(state)
	if err != nil {
		resp.Diagnostics.AddError("invalid RIP key-chain state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	chainExists, keyExists, err := c.Switch().RIPKeyChainKeyState(setting)
	if err != nil {
		resp.Diagnostics.AddError("read RIP key-chain state", err.Error())
		return
	}
	if !chainExists || !keyExists {
		resp.State.RemoveResource(ctx)
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ripKeyChainKeyResource) Update(context.Context, resource.UpdateRequest, *resource.UpdateResponse) {
}

func (r *ripKeyChainKeyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ripKeyChainKeyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	setting, err := ripKeyChainKeySetting(state)
	if err != nil {
		resp.Diagnostics.AddError("invalid RIP key-chain state", err.Error())
		return
	}
	c, err := connectRIPClient(ctx, r.client)
	if err != nil {
		resp.Diagnostics.AddError("connect to switch", err.Error())
		return
	}
	defer c.Close()
	if err := c.Switch().SetRIPKeyChainKey(setting, false); err != nil {
		resp.Diagnostics.AddError("delete empty RIP key ID", err.Error())
	}
}

func ripKeyChainKeySetting(model ripKeyChainKeyModel) (client.RIPKeyChainKey, error) {
	setting := client.RIPKeyChainKey{KeyChain: model.KeyChain.ValueString(), KeyID: int(model.KeyID.ValueInt64())}
	if err := setting.Validate(); err != nil {
		return client.RIPKeyChainKey{}, fmt.Errorf("invalid key-chain key: %w", err)
	}
	return setting, nil
}
