package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPKeyChainKey describes an empty key identifier in a dedicated key chain.
// Secret-bearing key-string commands are intentionally outside this API.
type RIPKeyChainKey struct {
	KeyChain string
	KeyID    int
}

// Validate checks the key-chain name and firmware-reported identifier range.
func (k RIPKeyChainKey) Validate() error {
	if !aclNamePattern.MatchString(k.KeyChain) {
		return fmt.Errorf("invalid RIP key-chain name")
	}
	if k.KeyID < 0 || k.KeyID > 2147483647 {
		return fmt.Errorf("RIP key ID must be between 0 and 2147483647")
	}
	return nil
}

// KeyChainCommand returns the exact global key-chain command.
func (k RIPKeyChainKey) KeyChainCommand() string {
	return "key chain " + k.KeyChain
}

// KeyCommand returns the exact empty key-ID command.
func (k RIPKeyChainKey) KeyCommand() string {
	return "key " + strconv.Itoa(k.KeyID)
}

// RIPKeyChainKeyState reports whether the dedicated chain and empty key ID exist.
// It refuses to manage a chain containing any other command, without exposing it.
func (s *Switch) RIPKeyChainKeyState(setting RIPKeyChainKey) (chainExists, keyExists bool, err error) {
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, false, fmt.Errorf("read running configuration: %w", err)
	}
	return parseRIPKeyChainKey(config, setting)
}

func parseRIPKeyChainKey(config string, setting RIPKeyChainKey) (chainExists, keyExists bool, err error) {
	lines := strings.Split(config, "\n")
	inside := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inside {
			if strings.EqualFold(trimmed, setting.KeyChainCommand()) {
				inside = true
				chainExists = true
			}
			continue
		}
		if trimmed == "" || trimmed == "!" || (line != "" && line[0] != ' ' && line[0] != '\t') {
			inside = false
			continue
		}
		if trimmed != setting.KeyCommand() || keyExists {
			return false, false, fmt.Errorf("RIP key chain contains unsupported configuration; refusing to inspect or modify it")
		}
		keyExists = true
	}
	return chainExists, keyExists, nil
}

// SetRIPKeyChainKey creates or removes a dedicated key chain with one empty key ID.
func (s *Switch) SetRIPKeyChainKey(setting RIPKeyChainKey, present bool) error {
	chainExists, keyExists, err := s.RIPKeyChainKeyState(setting)
	if err != nil {
		return err
	}
	if present {
		if chainExists {
			return fmt.Errorf("RIP key chain already exists; refusing takeover")
		}
		if err := s.client.Configure("config", setting.KeyChainCommand(), setting.KeyCommand(), "end"); err != nil {
			return fmt.Errorf("create empty RIP key ID: %w", err)
		}
	} else {
		if !chainExists {
			return nil
		}
		if !keyExists {
			return fmt.Errorf("RIP key chain exists without the managed key ID; refusing deletion")
		}
		if err := s.client.Configure("config", setting.KeyChainCommand(), "no "+setting.KeyCommand(), "end"); err != nil {
			return fmt.Errorf("remove empty RIP key ID: %w", err)
		}
		if err := s.client.Configure("config", "no "+setting.KeyChainCommand(), "end"); err != nil {
			return fmt.Errorf("remove empty RIP key chain: %w", err)
		}
	}
	actualChain, actualKey, err := s.RIPKeyChainKeyState(setting)
	if err != nil {
		return fmt.Errorf("verify RIP key-chain state: %w", err)
	}
	if actualChain != present || actualKey != present {
		return fmt.Errorf("RIP key-chain state differs after configuration")
	}
	return nil
}
