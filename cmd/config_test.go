package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
)

func TestConfigInitCreatesDefaultsAndRequiresForceToReplace(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	if err := (&InitConfigCmd{}).Run(); err != nil {
		t.Fatalf("initial config init error = %v", err)
	}
	path := filepath.Join(home, ".OllaClip.toml")
	first, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(first), "[prompts]") || !strings.Contains(string(first), "[systems]") {
		t.Fatalf("default config missing sample sections:\n%s", first)
	}
	if err := (&InitConfigCmd{}).Run(); err == nil {
		t.Fatal("second config init without force should fail")
	}
	if err := utils.WriteConfig(utils.ConfigToml{Flags: utils.Flags{Model: "custom"}}); err != nil {
		t.Fatal(err)
	}
	if err := (&InitConfigCmd{Force: true}).Run(); err != nil {
		t.Fatalf("forced config init error = %v", err)
	}
	got, err := utils.ReadConfigAsStruct()
	if err != nil {
		t.Fatal(err)
	}
	if got.Model != "qwen3:0.6b" {
		t.Errorf("forced init model = %q, want default", got.Model)
	}
}

func TestPromptAndSystemCommandsWorkWithoutExistingConfig(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)

	if err := (&AddPromptCmd{Short: "review", Long: "Review this text"}).Run(); err != nil {
		t.Fatalf("add prompt without config: %v", err)
	}
	if err := (&AddSystemCmd{Short: "editor", Long: "Act as an editor"}).Run(); err != nil {
		t.Fatalf("add system without config: %v", err)
	}
	if err := (&AddPromptCmd{Short: "review", Long: "Replacement"}).Run(); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("duplicate prompt error = %v", err)
	}
	if err := (&AddPromptCmd{Short: "review", Long: "Replacement", Force: true}).Run(); err != nil {
		t.Fatalf("force prompt replacement: %v", err)
	}
	if err := (&AddSystemCmd{Short: "editor", Long: "Replacement"}).Run(); err == nil || !strings.Contains(err.Error(), "system prompt") {
		t.Fatalf("duplicate system error = %v", err)
	}
	config, err := utils.ReadConfigAsStruct()
	if err != nil {
		t.Fatal(err)
	}
	if config.Prompts.Entries["review"] != "Replacement" || config.Systems.Entries["editor"] != "Act as an editor" {
		t.Fatalf("add commands did not persist entries: %#v", config)
	}
	if err := (&RemovePromptCmd{Short: "review"}).Run(); err != nil {
		t.Fatalf("remove prompt: %v", err)
	}
	if err := (&RemoveSystemCmd{Short: "editor"}).Run(); err != nil {
		t.Fatalf("remove system: %v", err)
	}
}
