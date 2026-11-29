package main

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// Syntax and configuration only: never execute the service/tunnel launcher.
func TestNormalPOILauncherConfiguration(t *testing.T) {
	raw, err := os.ReadFile("sailgo.sh")
	if err != nil {
		t.Fatal(err)
	}
	if output, err := exec.Command("bash", "-n", "sailgo.sh").CombinedOutput(); err != nil {
		t.Fatalf("launcher syntax: %v: %s", err, output)
	}
	script := string(raw)
	start := strings.Index(script, "nohup \"$HOME/projects/sailing-go/sailing-go\" -server")
	activity := strings.Index(script, "source \"$ACTIVITY_ENV\"")
	if start < 0 || activity < 0 || activity >= start {
		t.Fatal("normal launch or activity configuration missing")
	}
	for _, line := range []string{
		`export SAILING_POI_GENERATION="$HOME/projects/sailing-go/private/poi-california-2026-11-18.0/generation"`,
		`export SAILING_POI_WEBSITES_SHA256="7ba2c379c876d51bc702e4865e041e0ace0b4a149103f38da69b6e52f71f4206"`,
		`export SAILING_POI_MARINE_ASSET="$HOME/projects/sailing-go/assets/marine_places.json"`,
	} {
		at := strings.Index(script, line+"\n")
		if at <= activity || at >= start || strings.Count(script, line+"\n") != 1 {
			t.Fatalf("expected exactly one reviewed POI export before server launch: %s", line)
		}
	}
	for _, obsolete := range []string{"SAILING_POI_MARINE_PREVIEW_ASSET", "SAILING_POI_MARINE_PREVIEW_TOKEN", "X-POI-Local-Preview", "SAILING_ACTIVITY_TEST_LISTEN"} {
		if strings.Contains(script, obsolete) {
			t.Fatalf("unexpected preview configuration: %s", obsolete)
		}
	}
}
