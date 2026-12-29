package cmd

import (
	"fmt"
	"sort"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
)

type PromptCmd struct {
	Add    AddPromptCmd    `cmd:"" help:"Add a shorthand notation prompt to the config."`
	Remove RemovePromptCmd `cmd:"" help:"Remove a shorthand notation prompt from the config."`
	List   ListPromptCmd   `cmd:"" help:"List all shorthand notation prompts available in the config."`
}

type AddPromptCmd struct {
	Short string `arg:"" help:"Shorthand notation of the prompt."`
	Long  string `arg:"" help:"Full prompt to be expanded from the shorthand notation."`
	Force bool   `short:"f" help:"If true, will replace prompt, even if it exists."`
}

type RemovePromptCmd struct {
	Short string `arg:"" help:"Shorthand notation of prompt to be removed."`
}

type ListPromptCmd struct {
}

// --- Plain prompt command

func (c *PromptCmd) Run() error {
	return nil
}

func (c *AddPromptCmd) Run() error {
	if c.Short == "" || c.Long == "" {
		return fmt.Errorf("prompt shorthand and text must both be non-empty")
	}
	prompts, err := utils.GetPredefinedPromptsFromToml()
	if err != nil {
		return err
	}
	if prompts.Entries == nil {
		prompts.Entries = make(map[string]string)
	}
	if !c.Force {
		if _, exists := prompts.Entries[c.Short]; exists {
			return fmt.Errorf("prompt '%s' already exists. Use '--force' to override it", c.Short)
		}
	}

	prompts.Entries[c.Short] = c.Long
	return updateConfigWithPrompts(prompts)
}

func (c *ListPromptCmd) Run() error {
	prompts, err := utils.GetPredefinedPromptsFromToml()
	if err != nil {
		return err
	}
	printEntries("Prompts", prompts.Entries)
	return nil
}

func (c *RemovePromptCmd) Run() error {
	prompts, err := utils.GetPredefinedPromptsFromToml()
	if err != nil {
		return err
	}
	if _, exists := prompts.Entries[c.Short]; !exists {
		return fmt.Errorf("prompt '%s' does not exist", c.Short)
	}

	delete(prompts.Entries, c.Short)
	return updateConfigWithPrompts(prompts)
}

func updateConfigWithPrompts(prompts utils.Prompts) error {
	currentConfig, err := utils.ReadConfigAsStruct()
	if err != nil {
		return err
	}
	currentConfig.Prompts = prompts
	return utils.WriteConfig(currentConfig)
}

func printEntries(title string, entries map[string]string) {
	fmt.Printf("%s:\n", title)
	keys := make([]string, 0, len(entries))
	for key := range entries {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	if len(keys) == 0 {
		fmt.Println("  (none)")
		return
	}
	for _, key := range keys {
		fmt.Printf("  %s: %s\n", key, entries[key])
	}
}
