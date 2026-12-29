package cmd

import (
	"fmt"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
)

type SystemCmd struct {
	Add    AddSystemCmd    `cmd:"" help:"Add a system prompt to the config."`
	Remove RemoveSystemCmd `cmd:"" help:"Remove a system prompt from the config."`
	List   ListSystemCmd   `cmd:"" help:"List all system prompts."`
}

type AddSystemCmd struct {
	Short string `arg:"" help:"Shorthand notation of the prompt."`
	Long  string `arg:"" help:"Full prompt to be expanded from the shorthand notation."`
	Force bool   `short:"f" help:"If true, will replace prompt, even if it exists."`
}

type RemoveSystemCmd struct {
	Short string `arg:"" help:"Shorthand notation of prompt to be removed."`
}

type ListSystemCmd struct {
}

// --- Plain prompt command

func (c *SystemCmd) Run() error {
	return nil
}

func (c *AddSystemCmd) Run() error {
	if c.Short == "" || c.Long == "" {
		return fmt.Errorf("system shorthand and text must both be non-empty")
	}
	systems, err := utils.GetPredefinedSystemsFromToml()
	if err != nil {
		return err
	}
	if systems.Entries == nil {
		systems.Entries = make(map[string]string)
	}
	if !c.Force {
		if _, exists := systems.Entries[c.Short]; exists {
			return fmt.Errorf("system prompt '%s' already exists. Use '--force' to override it", c.Short)
		}
	}

	systems.Entries[c.Short] = c.Long
	return updateConfigWithSystems(systems)
}

func (c *ListSystemCmd) Run() error {
	systems, err := utils.GetPredefinedSystemsFromToml()
	if err != nil {
		return err
	}
	printEntries("Systems", systems.Entries)
	return nil
}

func (c *RemoveSystemCmd) Run() error {
	systems, err := utils.GetPredefinedSystemsFromToml()
	if err != nil {
		return err
	}
	if _, exists := systems.Entries[c.Short]; !exists {
		return fmt.Errorf("system prompt '%s' does not exist", c.Short)
	}

	delete(systems.Entries, c.Short)
	return updateConfigWithSystems(systems)
}

func updateConfigWithSystems(systems utils.Systems) error {
	currentConfig, err := utils.ReadConfigAsStruct()
	if err != nil {
		return err
	}
	currentConfig.Systems = systems
	return utils.WriteConfig(currentConfig)
}
