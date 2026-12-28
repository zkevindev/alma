package sidecar

import (
	"os"
	"slices"
	"testing"
)

func TestAsterionHomeForBackendOnly(t *testing.T) {
	t.Setenv("HOME", "/Users/example")
	t.Setenv("ASTERION_SERVER_HOME", "/Users/example/LAN/home")
	got := sidecarEnv([]string{"HOME=/Users/example", "ASTERION_SERVER_HOME=/Users/example/LAN/home", "ALMA_DATA_DIR=/Users/example/LAN"})
	if !slices.Equal(got, []string{"HOME=/Users/example/LAN/home", "ALMA_DATA_DIR=/Users/example/LAN"}) || os.Getenv("HOME") != "/Users/example" {
		t.Fatal("GUI and backend must keep distinct home directories")
	}
	t.Setenv("ASTERION_SERVER_HOME", "")
	if got := sidecarEnv([]string{"HOME=/Users/example"}); !slices.Equal(got, []string{"HOME=/Users/example"}) {
		t.Fatal("changed standard home")
	}
}
