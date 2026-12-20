package main

import (
	"context"
	"testing"

	"github.com/coreos/go-systemd/v22/dbus"
)

const stateMaintenance = "maintenance"

func makeState(s string) SystemdState {
	p := dbus.PropType(s)

	return SystemdState{&p}
}

func TestStateIsRunning(t *testing.T) {
	t.Parallel()

	running := makeState("running")

	if !running.IsRunning() {
		t.Error("Expected Value to be running")
	}

	notRunningStateStrings := []string{
		"initializing",
		"starting",
		"degraded",
		stateMaintenance,
		"stopping",
		"offline",
		"unknown",
	}

	for _, state := range notRunningStateStrings {
		s := makeState(state)

		if s.IsRunning() {
			t.Errorf("Expected \"%s\" state to be not running", state)
		}
	}
}

func TestStateString(t *testing.T) {
	t.Parallel()

	stateStrings := []string{
		"initializing",
		"starting",
		"running",
		"degraded",
		stateMaintenance,
		"stopping",
		"offline",
		"unknown",
	}

	for _, state := range stateStrings {
		s := makeState(state)

		if s.String() != state {
			t.Errorf("Expected state to be \"%s\", got \"%v\"", state, s.String())
		}
	}
}

func TestGetState(t *testing.T) {
	t.Parallel()

	_, err := State(context.Background())
	if err != nil {
		t.Skipf("Could not get state: %v", err)
	}
}
