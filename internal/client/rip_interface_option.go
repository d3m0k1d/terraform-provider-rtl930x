package client

import (
	"fmt"
	"net/netip"
)

const (
	RIPInterfaceOptionSendPacketDisabled     = "send-packet-disabled"
	RIPInterfaceOptionReceivePacketDisabled  = "receive-packet-disabled"
	RIPInterfaceOptionSplitHorizonDisabled   = "split-horizon-disabled"
	RIPInterfaceOptionCiscoCompatibleAuth    = "cisco-compatible-authentication"
	RIPInterfaceOptionAuthenticationMD5      = "authentication-md5"
	RIPInterfaceOptionAuthenticationText     = "authentication-text"
	RIPInterfaceOptionAuthenticationString   = "authentication-string"
	RIPInterfaceOptionAuthenticationKeyChain = "authentication-key-chain"
	RIPInterfaceOptionAggregateAddress       = "aggregate-address"
)

// RIPInterfaceOption describes one exact Vlan1 RIP setting with lifecycle evidence.
type RIPInterfaceOption struct {
	Interface string
	Option    string
	Prefix    string
	Value     string
}

// Validate checks the supported Vlan1 option and its optional aggregate prefix.
func (o RIPInterfaceOption) Validate() error {
	if o.Interface != "Vlan1" {
		return fmt.Errorf("only RIP interface Vlan1 is supported")
	}
	switch o.Option {
	case RIPInterfaceOptionSendPacketDisabled,
		RIPInterfaceOptionReceivePacketDisabled,
		RIPInterfaceOptionSplitHorizonDisabled,
		RIPInterfaceOptionCiscoCompatibleAuth,
		RIPInterfaceOptionAuthenticationMD5,
		RIPInterfaceOptionAuthenticationText:
		if o.Prefix != "" {
			return fmt.Errorf("prefix is not valid for RIP interface option %q", o.Option)
		}
		if o.Value != "" {
			return fmt.Errorf("value is not valid for RIP interface option %q", o.Option)
		}
	case RIPInterfaceOptionAuthenticationString:
		if o.Prefix != "" {
			return fmt.Errorf("prefix is not valid for RIP interface option %q", o.Option)
		}
		if !validRIPAuthenticationString(o.Value) {
			return fmt.Errorf("RIP authentication string must contain 1 to 16 printable non-space ASCII characters")
		}
	case RIPInterfaceOptionAuthenticationKeyChain:
		if o.Prefix != "" {
			return fmt.Errorf("prefix is not valid for RIP interface option %q", o.Option)
		}
		if !aclNamePattern.MatchString(o.Value) {
			return fmt.Errorf("RIP authentication key-chain name is invalid")
		}
	case RIPInterfaceOptionAggregateAddress:
		if o.Value != "" {
			return fmt.Errorf("value is not valid for RIP interface option %q", o.Option)
		}
		prefix, err := netip.ParsePrefix(o.Prefix)
		if err != nil || !prefix.Addr().Is4() || !supportedRIPAggregatePrefixLength(prefix.Bits()) || prefix != prefix.Masked() {
			return fmt.Errorf("aggregate prefix must use a tested canonical IPv4 prefix length")
		}
	default:
		return fmt.Errorf("unsupported RIP interface option")
	}
	return nil
}

func validRIPAuthenticationString(value string) bool {
	if len(value) < 1 || len(value) > 16 {
		return false
	}
	for i := 0; i < len(value); i++ {
		if value[i] < 0x21 || value[i] > 0x7e {
			return false
		}
	}
	return true
}

func supportedRIPAggregatePrefixLength(bits int) bool {
	switch bits {
	case 23, 24, 25, 26, 30:
		return true
	default:
		return false
	}
}

// Command returns the exact firmware-tested command for the option.
func (o RIPInterfaceOption) Command() string {
	switch o.Option {
	case RIPInterfaceOptionSendPacketDisabled:
		return "no ip rip send-packet"
	case RIPInterfaceOptionReceivePacketDisabled:
		return "no ip rip receive-packet"
	case RIPInterfaceOptionSplitHorizonDisabled:
		return "no ip rip split-horizon"
	case RIPInterfaceOptionCiscoCompatibleAuth:
		return "ip rip authentication cisco-compatible"
	case RIPInterfaceOptionAuthenticationMD5:
		return "ip rip authentication mode md5"
	case RIPInterfaceOptionAuthenticationText:
		return "ip rip authentication mode text"
	case RIPInterfaceOptionAuthenticationString:
		return "ip rip authentication string " + o.Value
	case RIPInterfaceOptionAuthenticationKeyChain:
		return "ip rip authentication key-chain " + o.Value
	case RIPInterfaceOptionAggregateAddress:
		return "ip rip aggregate-address " + o.Prefix
	default:
		return ""
	}
}

func (o RIPInterfaceOption) inverse() string {
	switch o.Option {
	case RIPInterfaceOptionSendPacketDisabled:
		return "ip rip send-packet"
	case RIPInterfaceOptionReceivePacketDisabled:
		return "ip rip receive-packet"
	case RIPInterfaceOptionSplitHorizonDisabled:
		return "ip rip split-horizon poisoned"
	case RIPInterfaceOptionCiscoCompatibleAuth:
		return "no ip rip authentication cisco-compatible"
	case RIPInterfaceOptionAuthenticationMD5:
		return "no ip rip authentication mode md5"
	case RIPInterfaceOptionAuthenticationText:
		return "no ip rip authentication mode text"
	case RIPInterfaceOptionAuthenticationString:
		return "no ip rip authentication string"
	case RIPInterfaceOptionAuthenticationKeyChain:
		return "no ip rip authentication key-chain"
	case RIPInterfaceOptionAggregateAddress:
		return "no " + o.Command()
	default:
		return ""
	}
}
