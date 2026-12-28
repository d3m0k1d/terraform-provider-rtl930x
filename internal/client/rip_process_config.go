package client

import (
	"fmt"
	"strings"
)

func readRIPProcessConfigLines(s *Switch) (bool, []string, error) {
	config, err := s.Execute("show running-config")
	if err != nil {
		return false, nil, fmt.Errorf("read running configuration: %w", err)
	}
	processExists, lines := ripProcessLines(config)
	return processExists, lines, nil
}

// ripProcessLines returns the RIP stanza and its nonempty child lines.
func ripProcessLines(config string) (exists bool, lines []string) {
	inRIP := false
	for _, line := range strings.Split(config, "\n") {
		trimmed := strings.TrimSpace(line)
		lower := strings.ToLower(trimmed)
		if strings.HasPrefix(lower, "router ") {
			inRIP = lower == "router rip"
			if inRIP {
				exists = true
			}
			continue
		}
		if !inRIP || trimmed == "" {
			continue
		}
		if trimmed == "!" || lower == "end" {
			inRIP = false
			continue
		}
		lines = append(lines, trimmed)
	}
	return exists, lines
}
