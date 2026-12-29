package utils

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/pelletier/go-toml/v2"
)

type ConfigToml struct {
	Flags
	Prompts
	Systems
}

type Flags struct {
	Think      bool   `short:"t" help:"Enable thinking mode when supported; otherwise add /no_think when disabled" negatable:"" toml:"think"`
	Silent     bool   `short:"s" help:"Suppress printing the response to stdout" negatable:"" toml:"silent"`
	Replace    bool   `short:"r" help:"Copy the response to the clipboard" negatable:"" toml:"replace"`
	Model      string `short:"m" help:"Ollama model to use" default:"qwen3:0.6b" toml:"model"`
	Notify     bool   `short:"n" help:"Display a desktop notification when finished" negatable:"" toml:"notify"`
	Expand     bool   `short:"e" help:"Expand prompt and system shorthand from $HOME/.OllaClip.toml" negatable:"" toml:"expand"`
	System     string `help:"(Optional) System prompt to pass to model. Can be expanded into long version." toml:"system"`
	OllamaHost string `help:"Ollama server host" env:"OLLAMA_HOST" default:"127.0.0.1:11434" toml:"ollama_host"`
}

type Prompts struct {
	Entries map[string]string `toml:"prompts"`
}

type Systems struct {
	Entries map[string]string `toml:"systems"`
}

func DefaultConfig() ConfigToml {
	return ConfigToml{
		Flags: Flags{
			Model:      "qwen3:0.6b",
			OllamaHost: "127.0.0.1:11434",
		},
		Prompts: Prompts{Entries: map[string]string{
			"example": "Summarize the clipboard content in a few clear sentences.",
		}},
		Systems: Systems{Entries: map[string]string{
			"concise": "Respond clearly and concisely.",
		}},
	}
}

func ExpandPromptFromToml(predefined string) (string, error) {
	if predefined == "" {
		return "", nil
	}

	prePrompts, err := GetPredefinedPromptsFromToml()
	if err != nil {
		return "", err
	}

	expanded := prePrompts.Entries[predefined]

	// If no expansion found, just return incoming prompt
	if expanded == "" {
		keys := sortedKeys(prePrompts.Entries)
		Logger.Warnf("could not find predefined prompt \"%s\" in config file.\nAvailable prompts:\n%s", predefined, keys)
		return predefined, nil
	}

	return expanded, nil

}

func ExpandSystemFromToml(predefined string) (string, error) {
	if predefined == "" {
		return "", nil
	}

	preSystems, err := GetPredefinedSystemsFromToml()
	if err != nil {
		return "", err
	}

	expanded := preSystems.Entries[predefined]

	if expanded == "" {
		keys := sortedKeys(preSystems.Entries)
		Logger.Warnf("could not find predefined system prompt \"%s\" in config file.\nAvailable system prompts:\n%s", predefined, keys)
		return predefined, nil
	}

	return expanded, nil

}

func GetConfigPath() (string, error) {

	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}

	configFile := filepath.Join(home, ".OllaClip.toml")
	return configFile, nil
}

func ReadConfigAsBytes() ([]byte, error) {
	configPath, err := GetConfigPath()
	if err != nil {
		return nil, err
	}
	config, err := os.ReadFile(configPath)
	if err != nil {
		return nil, err
	}
	return config, nil
}

func ReadConfigAsStruct() (ConfigToml, error) {
	raw, err := ReadConfigAsBytes()
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return DefaultConfig(), nil
		}
		return ConfigToml{}, err
	}
	config := ConfigToml{}
	err = toml.Unmarshal(raw, &config)
	if err != nil {
		return ConfigToml{}, err
	}
	if config.Prompts.Entries == nil {
		config.Prompts.Entries = make(map[string]string)
	}
	if config.Systems.Entries == nil {
		config.Systems.Entries = make(map[string]string)
	}
	return config, nil
}

func GetPredefinedPromptsFromToml() (Prompts, error) {
	config, err := ReadConfigAsStruct()
	if err != nil {
		return Prompts{}, err
	}
	return config.Prompts, nil
}

func GetPredefinedSystemsFromToml() (Systems, error) {
	config, err := ReadConfigAsStruct()
	if err != nil {
		return Systems{}, err
	}
	return config.Systems, nil
}

func WriteConfig(config ConfigToml) error {
	configPath, err := GetConfigPath()
	if err != nil {
		return err
	}
	return WriteConfigToPath(configPath, config)
}

func WriteConfigToPath(configPath string, config ConfigToml) error {
	content, err := toml.Marshal(config)
	if err != nil {
		return fmt.Errorf("marshal config: %w", err)
	}
	if err := os.WriteFile(configPath, content, 0600); err != nil {
		return fmt.Errorf("write config %s: %w", configPath, err)
	}
	return nil
}

func sortedKeys(entries map[string]string) []string {
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
