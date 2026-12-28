package client

import (
	"fmt"
	"strconv"
	"strings"
)

// RIPRedistribution describes one tested redistribution source in the RIP process.
type RIPRedistribution struct {
	Source    string
	ProcessID int
	Metric    *int
}

// Validate checks a supported exact redistribution form.
func (r RIPRedistribution) Validate() error {
	switch r.Source {
	case "bgp", "kernel", "isis", "connected", "static":
		if r.ProcessID != 0 {
			return fmt.Errorf("process ID is only valid for OSPF redistribution")
		}
	case "ospf":
		if r.ProcessID < 1 || r.ProcessID > 65535 {
			return fmt.Errorf("OSPF process ID must be between 1 and 65535")
		}
	default:
		return fmt.Errorf("unsupported RIP redistribution source")
	}
	if r.Metric != nil {
		if *r.Metric < 0 || *r.Metric > 16 {
			return fmt.Errorf("RIP redistribution metric must be between 0 and 16")
		}
	}
	return nil
}

// Command returns the exact tested RIP redistribution command.
func (r RIPRedistribution) Command() string {
	command := "redistribute " + r.Source
	if r.Source == "ospf" {
		command += " " + strconv.Itoa(r.ProcessID)
	}
	if r.Metric != nil {
		command += " metric " + strconv.Itoa(*r.Metric)
	}
	return command
}

// RIPRedistributeConnectedMetricState reports whether one tested connected-route metric is configured.
func (s *Switch) RIPRedistributeConnectedMetricState(metric int) (bool, bool, error) {
	setting := RIPRedistribution{Source: "connected", Metric: &metric}
	return s.RIPRedistributionState(setting)
}

// SetRIPRedistributeConnectedMetric creates or removes a connected-route redistribution metric.
func (s *Switch) SetRIPRedistributeConnectedMetric(metric int, present bool) error {
	setting := RIPRedistribution{Source: "connected", Metric: &metric}
	return s.SetRIPRedistribution(setting, present)
}

// RIPRedistributionState reports whether one exact tested source is configured.
func (s *Switch) RIPRedistributionState(setting RIPRedistribution) (processExists bool, configured bool, err error) {
	if err := setting.Validate(); err != nil {
		return false, false, err
	}
	processExists, lines, err := readRIPProcessConfigLines(s)
	if err != nil {
		return false, false, err
	}
	configured, err = parseRIPRedistribution(lines, setting)
	return processExists, configured, err
}

func parseRIPRedistribution(lines []string, setting RIPRedistribution) (bool, error) {
	wanted := setting.Command()
	configured := false
	for _, line := range lines {
		if line == wanted {
			if configured {
				return false, fmt.Errorf("duplicate RIP redistribution statement")
			}
			configured = true
			continue
		}
		if setting.Source == "ospf" {
			fields := strings.Fields(line)
			if len(fields) >= 3 && fields[0] == "redistribute" && fields[1] == "ospf" {
				processID, err := strconv.Atoi(fields[2])
				if err != nil {
					return false, fmt.Errorf("invalid RIP OSPF redistribution process ID")
				}
				if processID == setting.ProcessID {
					return false, fmt.Errorf("unsupported RIP OSPF redistribution options")
				}
			}
			continue
		}
		if setting.Metric != nil && line == "redistribute "+setting.Source {
			return false, fmt.Errorf("unsupported RIP %s redistribution form", setting.Source)
		}
		if (setting.Source == "connected" || setting.Source == "static") && strings.HasPrefix(line, "redistribute "+setting.Source) {
			return false, fmt.Errorf("unsupported RIP %s redistribution form", setting.Source)
		}
		if strings.HasPrefix(line, "redistribute "+setting.Source+" ") {
			return false, fmt.Errorf("unsupported RIP redistribution options")
		}
	}
	return configured, nil
}

// SetRIPRedistribution creates or removes one exact tested redistribution statement.
func (s *Switch) SetRIPRedistribution(setting RIPRedistribution, present bool) error {
	if err := setting.Validate(); err != nil {
		return err
	}
	processExists, configured, err := s.RIPRedistributionState(setting)
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist")
	}
	if configured == present {
		if present {
			return fmt.Errorf("RIP redistribution is already configured")
		}
		return nil
	}
	command := setting.Command()
	if !present {
		if setting.Metric != nil {
			command = "no redistribute " + setting.Source
			if setting.Source == "ospf" {
				command += " " + strconv.Itoa(setting.ProcessID)
			}
		} else {
			command = "no " + command
		}
	}
	if err := s.client.Configure("config", "router rip", command, "end"); err != nil {
		return fmt.Errorf("configure RIP redistribution: %w", err)
	}
	actualProcess, actual, err := s.RIPRedistributionState(setting)
	if err != nil {
		return fmt.Errorf("verify RIP redistribution: %w", err)
	}
	if !actualProcess || actual != present {
		return fmt.Errorf("RIP redistribution differs after configuration")
	}
	return nil
}
