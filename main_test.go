package main

import (
	"os"
	"testing"
)

//nolint:paralleltest // A test that calls t.Setenv cannot run in parallel.
func TestGetAddr(t *testing.T) {
	tests := []string{
		":8080",
		"127.0.0.1:8000",
	}

	for _, test := range tests {
		t.Setenv("SYSTEMD_STATE_ADDR", test)
		addr := getAddr()

		if addr != test {
			t.Errorf("Expected address to be \"%s\" bit got \"%s\"", test, addr)
		}
	}
}

func TestGetAddrUnset(t *testing.T) {
	// t.Setenv restores the variable when the test ends.
	t.Setenv("SYSTEMD_STATE_ADDR", "")

	err := os.Unsetenv("SYSTEMD_STATE_ADDR")
	if err != nil {
		t.Fatal(err)
	}

	addr := getAddr()

	if addr != ":80" {
		t.Errorf("Expected address to be \":80\" bit got \"%s\"", addr)
	}
}
