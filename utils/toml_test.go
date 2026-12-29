package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func useTempConfigHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	return home
}

func TestConfigWriteReadAndShorthandExpansion(t *testing.T) {
	home := useTempConfigHome(t)
	config := ConfigToml{
		Flags:   Flags{Model: "test-model", OllamaHost: "localhost:11434"},
		Prompts: Prompts{Entries: map[string]string{"sum": "Summarize this text."}},
		Systems: Systems{Entries: map[string]string{"brief": "Be concise."}},
	}

	if err := WriteConfig(config); err != nil {
		t.Fatalf("WriteConfig() error = %v", err)
	}
	path := filepath.Join(home, ".OllaClip.toml")
	if _, err := os.Stat(path); err != nil {
		t.Fatalf("config was not created: %v", err)
	}

	got, err := ReadConfigAsStruct()
	if err != nil {
		t.Fatalf("ReadConfigAsStruct() error = %v", err)
	}
	if got.Model != "test-model" || got.Prompts.Entries["sum"] != "Summarize this text." || got.Systems.Entries["brief"] != "Be concise." {
		t.Fatalf("unexpected config round-trip: %#v", got)
	}

	prompt, err := ExpandPromptFromToml("sum")
	if err != nil || prompt != "Summarize this text." {
		t.Fatalf("ExpandPromptFromToml() = %q, %v", prompt, err)
	}
	system, err := ExpandSystemFromToml("brief")
	if err != nil || system != "Be concise." {
		t.Fatalf("ExpandSystemFromToml() = %q, %v", system, err)
	}
}

func TestMissingConfigUsesDefaultsAndUnknownShorthandIsUnchanged(t *testing.T) {
	useTempConfigHome(t)
	config, err := ReadConfigAsStruct()
	if err != nil {
		t.Fatalf("ReadConfigAsStruct() on missing file error = %v", err)
	}
	if config.Model != "qwen3:0.6b" || config.Prompts.Entries["example"] == "" || config.Systems.Entries["concise"] == "" {
		t.Fatalf("missing-config defaults are incomplete: %#v", config)
	}

	prompt, err := ExpandPromptFromToml("unknown")
	if err != nil || prompt != "unknown" {
		t.Fatalf("unknown prompt expansion = %q, %v", prompt, err)
	}
	prompt, err = ExpandPromptFromToml("")
	if err != nil || prompt != "" {
		t.Fatalf("disabled prompt expansion = %q, %v", prompt, err)
	}
}

func TestConfigWriteAndParseErrorsAreReturned(t *testing.T) {
	if err := WriteConfigToPath(filepath.Join(t.TempDir(), "missing", "config.toml"), DefaultConfig()); err == nil {
		t.Fatal("WriteConfigToPath() expected a write error")
	}

	home := useTempConfigHome(t)
	path := filepath.Join(home, ".OllaClip.toml")
	if err := os.WriteFile(path, []byte("[prompts\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := ReadConfigAsStruct(); err == nil {
		t.Fatal("ReadConfigAsStruct() expected a TOML parse error")
	}
}

func TestConfigFileHasTOMLSections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	if err := WriteConfigToPath(path, DefaultConfig()); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	text := string(data)
	for _, expected := range []string{"[prompts]", "[systems]", "model = 'qwen3:0.6b'"} {
		if !strings.Contains(text, expected) {
			t.Errorf("config TOML missing %q:\n%s", expected, text)
		}
	}
}
