package client

import "fmt"

type ripProcessSettingMessages struct {
	alreadyConfigured string
	managedValueDiff  string
	configurePresent  string
	configureAbsent   string
	verify            string
	differs           string
}

func setRIPProcessSetting[T comparable](
	setting T,
	present bool,
	command string,
	inverse string,
	state func() (bool, T, bool, error),
	configure func(string) error,
	messages ripProcessSettingMessages,
) error {
	processExists, actual, configured, err := state()
	if err != nil {
		return err
	}
	if !processExists {
		return fmt.Errorf("RIP process does not exist")
	}
	if present {
		if configured {
			return fmt.Errorf("%s", messages.alreadyConfigured)
		}
	} else {
		if !configured {
			return nil
		}
		if actual != setting {
			return fmt.Errorf("%s", messages.managedValueDiff)
		}
		command = inverse
	}
	configureMessage := messages.configurePresent
	if !present {
		configureMessage = messages.configureAbsent
	}
	if err := configure(command); err != nil {
		return fmt.Errorf("%s: %w", configureMessage, err)
	}
	actualProcess, actual, configured, err := state()
	if err != nil {
		return fmt.Errorf("%s: %w", messages.verify, err)
	}
	if !actualProcess || configured != present || (present && actual != setting) {
		return fmt.Errorf("%s", messages.differs)
	}
	return nil
}
