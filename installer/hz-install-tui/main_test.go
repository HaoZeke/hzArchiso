package main

import (
	"io"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
)

func testConfig() installConfig {
	cfg := defaultConfig()
	cfg.targetDisk = "/dev/nvme0n1"
	return cfg
}

func keyPress(name string) tea.KeyPressMsg {
	switch name {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	default:
		return tea.KeyPressMsg{Text: name, Code: []rune(name)[0]}
	}
}

func TestInstallActionRequiresExactDiskConfirmation(t *testing.T) {
	m := newModel(testConfig())
	m.step = stepReview

	updated, _ := m.Update(keyPress("i"))
	got := updated.(model)

	if got.action != actionNone {
		t.Fatalf("install action should not run before confirmation, got %v", got.action)
	}
	if got.step == stepReview {
		t.Fatalf("install request should move to a confirmation step")
	}
}

func TestInstallConfirmationRejectsMismatchedDisk(t *testing.T) {
	m := newModel(testConfig())
	m.step = stepReview
	updated, _ := m.Update(keyPress("i"))
	confirming := updated.(model)
	confirming.input.SetValue("/dev/sda")

	updated, _ = confirming.Update(keyPress("enter"))
	got := updated.(model)

	if got.action != actionNone {
		t.Fatalf("mismatched confirmation should not run install, got %v", got.action)
	}
	if !strings.Contains(got.err, "confirmation did not match target disk") {
		t.Fatalf("expected mismatch error, got %q", got.err)
	}
}

func TestInstallConfirmationAcceptsExactDisk(t *testing.T) {
	m := newModel(testConfig())
	m.step = stepReview
	updated, _ := m.Update(keyPress("i"))
	confirming := updated.(model)
	confirming.input.SetValue("/dev/nvme0n1")

	updated, _ = confirming.Update(keyPress("enter"))
	got := updated.(model)

	if got.action != actionInstall {
		t.Fatalf("exact confirmation should run install, got %v", got.action)
	}
}

func TestParseArgsAppliesTerraProfileDefaults(t *testing.T) {
	cfg, err := parseArgs([]string{
		"--profile", "rgam5terra",
		"--target-disk", "/dev/nvme0n1",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}

	if cfg.profile != "rgam5terra" {
		t.Fatalf("profile = %q, want rgam5terra", cfg.profile)
	}
	if cfg.hostname != "rgam5terra" {
		t.Fatalf("hostname = %q, want rgam5terra", cfg.hostname)
	}
	if cfg.machineName != "rgam5terra" {
		t.Fatalf("machineName = %q, want rgam5terra", cfg.machineName)
	}
}

func TestParseArgsKeepsExplicitProfileNames(t *testing.T) {
	cfg, err := parseArgs([]string{
		"--profile", "rgam5terra",
		"--target-disk", "/dev/nvme0n1",
		"--hostname", "workstation",
		"--machine-name", "rgx1gen11",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}

	if cfg.hostname != "workstation" {
		t.Fatalf("hostname = %q, want workstation", cfg.hostname)
	}
	if cfg.machineName != "rgx1gen11" {
		t.Fatalf("machineName = %q, want rgx1gen11", cfg.machineName)
	}
}

func TestProfileFieldUpdatesHostDefaults(t *testing.T) {
	m := newModel(testConfig())
	m.field = fieldProfile
	m.loadField()
	m.input.SetValue("rgam5terra")
	m.saveField()

	if m.cfg.profile != "rgam5terra" {
		t.Fatalf("profile = %q, want rgam5terra", m.cfg.profile)
	}
	if m.cfg.hostname != "rgam5terra" {
		t.Fatalf("hostname = %q, want rgam5terra", m.cfg.hostname)
	}
	if m.cfg.machineName != "rgam5terra" {
		t.Fatalf("machineName = %q, want rgam5terra", m.cfg.machineName)
	}
}

func TestParseArgsAppliesSurfAlias(t *testing.T) {
	cfg, err := parseArgs([]string{
		"--profile", "rgSURFLat",
		"--target-disk", "/dev/nvme0n1",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.profile != "rgSURFLat" {
		t.Fatalf("profile = %q, want rgSURFLat", cfg.profile)
	}
	if cfg.hostname != "rgSURFLat" {
		t.Fatalf("hostname = %q, want rgSURFLat", cfg.hostname)
	}
	if cfg.machineName != "rgSURFLat" {
		t.Fatalf("machineName = %q, want rgSURFLat", cfg.machineName)
	}
}

func TestParseArgsAppliesGenericProfile(t *testing.T) {
	cfg, err := parseArgs([]string{
		"--profile", "generic",
		"--target-disk", "/dev/nvme0n1",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.hostname != "generic" {
		t.Fatalf("hostname = %q, want generic", cfg.hostname)
	}
	if cfg.machineName != "generic" {
		t.Fatalf("machineName = %q, want generic", cfg.machineName)
	}
}

func TestProfileFieldUpdatesSurfHostDefaults(t *testing.T) {
	m := newModel(testConfig())
	m.field = fieldProfile
	m.loadField()
	m.input.SetValue("surf")
	m.saveField()

	if m.cfg.profile != "surf" {
		t.Fatalf("profile = %q, want surf", m.cfg.profile)
	}
	if m.cfg.hostname != "rgSURFLat" {
		t.Fatalf("hostname = %q, want rgSURFLat", m.cfg.hostname)
	}
	if m.cfg.machineName != "rgSURFLat" {
		t.Fatalf("machineName = %q, want rgSURFLat", m.cfg.machineName)
	}
}

func TestParseArgsAppliesLatitudeProfileDefaults(t *testing.T) {
	cfg, err := parseArgs([]string{
		"--profile", "rglat5340",
		"--target-disk", "/dev/nvme0n1",
	}, io.Discard)
	if err != nil {
		t.Fatalf("parseArgs returned error: %v", err)
	}
	if cfg.hostname != "rglat5340" {
		t.Fatalf("hostname = %q, want rglat5340", cfg.hostname)
	}
	if cfg.machineName != "rglat5340" {
		t.Fatalf("machineName = %q, want rglat5340", cfg.machineName)
	}
	if cfg.timezone != "America/Chicago" {
		t.Fatalf("timezone = %q, want the rgx1gen11 default America/Chicago", cfg.timezone)
	}
}
