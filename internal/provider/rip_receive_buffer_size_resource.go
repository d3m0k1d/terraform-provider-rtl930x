package provider

import (
	"fmt"

	"github.com/d3m0k1d/terraform-provider-rtl930x/internal/client"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type ripReceiveBufferSizeModel struct {
	Bytes types.Int64 `tfsdk:"bytes"`
}

type ripReceiveBufferSizeResource = ripIntSettingResource[ripReceiveBufferSizeModel]

func NewRIPReceiveBufferSizeResource() resource.Resource {
	return newRIPReceiveBufferSizeResource()
}

func newRIPReceiveBufferSizeResource() *ripReceiveBufferSizeResource {
	return &ripReceiveBufferSizeResource{spec: &ripIntSettingResourceSpec[ripReceiveBufferSizeModel]{
		suffix:            "_rip_receive_buffer_size",
		description:       "Manages the tested process-level RIP UDP receive buffer size. Firmware help reports a range from 8192 through 2147483647 bytes.",
		attributeName:     "bytes",
		importDetail:      "Import ID must be an integer from 8192 through 2147483647.",
		invalidPlanTitle:  "invalid RIP receive-buffer size",
		invalidStateTitle: "invalid RIP receive-buffer state",
		modelValue: func(model ripReceiveBufferSizeModel) int64 {
			return model.Bytes.ValueInt64()
		},
		validate: func(value int) error {
			return (client.RIPReceiveBufferSize{Bytes: value}).Validate()
		},
		readState: func(sw *client.Switch) (bool, int, bool, error) {
			processExists, setting, configured, err := sw.RIPReceiveBufferSizeState()
			return processExists, setting.Bytes, configured, err
		},
		set: func(sw *client.Switch, value int, present bool) error {
			return sw.SetRIPReceiveBufferSize(client.RIPReceiveBufferSize{Bytes: value}, present)
		},
		createMessages: ripProcessSettingCreateMessages{
			readSetting:      "read RIP receive-buffer size",
			configuredTitle:  "RIP receive-buffer size already exists",
			configuredDetail: "Import the exact existing setting instead of taking it over.",
			createSetting:    "create RIP receive-buffer size",
		},
		readMessages: ripProcessSettingReadMessages[int]{
			readSetting: "read RIP receive-buffer size",
			driftTitle:  "RIP receive-buffer drift detected",
			readDriftDetail: func(actual, managed int) string {
				return fmt.Sprintf("actual receive-buffer size %d differs from managed size %d", actual, managed)
			},
			deleteDriftDetail: func(_, _ int) string {
				return "refusing to remove a changed receive-buffer size"
			},
			removeSetting: "remove RIP receive-buffer size",
		},
	}}
}
