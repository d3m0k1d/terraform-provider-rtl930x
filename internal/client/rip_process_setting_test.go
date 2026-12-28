package client

import (
	"errors"
	"strings"
	"testing"
)

func TestSetRIPProcessSetting(t *testing.T) {
	stateErr := errors.New("state failed")
	configureErr := errors.New("configure failed")
	verifyErr := errors.New("verify failed")
	messages := ripProcessSettingMessages{
		alreadyConfigured: "already configured",
		managedValueDiff:  "managed value changed",
		configurePresent:  "configure test setting",
		configureAbsent:   "remove test setting",
		verify:            "verify test setting",
		differs:           "test setting differs after configuration",
	}

	tests := []struct {
		name          string
		present       bool
		states        []settingTestState
		configureErr  error
		wantCommand   string
		wantErrorText string
	}{
		{name: "state error", present: true, states: []settingTestState{{err: stateErr}}, wantErrorText: stateErr.Error()},
		{name: "missing process", present: true, states: []settingTestState{{}}, wantErrorText: "RIP process does not exist"},
		{name: "already configured", present: true, states: []settingTestState{{process: true, configured: true}}, wantErrorText: "already configured"},
		{name: "delete missing is a no-op", states: []settingTestState{{process: true}}},
		{name: "managed value changed", states: []settingTestState{{process: true, value: 8, configured: true}}, wantErrorText: "managed value changed"},
		{name: "create", present: true, states: []settingTestState{{process: true}, {process: true, value: 7, configured: true}}, wantCommand: "set 7"},
		{name: "delete", states: []settingTestState{{process: true, value: 7, configured: true}, {process: true}}, wantCommand: "no set"},
		{name: "configure error", present: true, states: []settingTestState{{process: true}}, configureErr: configureErr, wantCommand: "set 7", wantErrorText: "configure test setting: configure failed"},
		{name: "inverse configure error", states: []settingTestState{{process: true, value: 7, configured: true}}, configureErr: configureErr, wantCommand: "no set", wantErrorText: "remove test setting: configure failed"},
		{name: "verify error", present: true, states: []settingTestState{{process: true}, {process: true, err: verifyErr}}, wantCommand: "set 7", wantErrorText: "verify test setting: verify failed"},
		{name: "verification mismatch", present: true, states: []settingTestState{{process: true}, {process: true}}, wantCommand: "set 7", wantErrorText: "test setting differs after configuration"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			stateCalls := 0
			var gotCommand string
			err := setRIPProcessSetting(7, test.present, "set 7", "no set", func() (bool, int, bool, error) {
				if stateCalls >= len(test.states) {
					t.Fatalf("unexpected state call %d", stateCalls+1)
				}
				state := test.states[stateCalls]
				stateCalls++
				return state.process, state.value, state.configured, state.err
			}, func(command string) error {
				gotCommand = command
				return test.configureErr
			}, messages)

			if test.wantCommand != gotCommand {
				t.Errorf("configured command = %q, want %q", gotCommand, test.wantCommand)
			}
			if test.wantErrorText == "" {
				if err != nil {
					t.Fatalf("setRIPProcessSetting() error = %v, want nil", err)
				}
			} else if err == nil || !strings.Contains(err.Error(), test.wantErrorText) {
				t.Fatalf("setRIPProcessSetting() error = %v, want text %q", err, test.wantErrorText)
			}
		})
	}
}

type settingTestState struct {
	process    bool
	value      int
	configured bool
	err        error
}
