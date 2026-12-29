package cmd

import (
	"fmt"
	"os"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
)

type ConfigCmd struct {
	Init InitConfigCmd `cmd:"" help:"Create default config at $HOME/.OllaClip.toml"`
	List ListConfigCmd `cmd:"" help:"List contents of config"`
}

// if user uses -f then it is forced to create a new config file.
type InitConfigCmd struct {
	Force bool `short:"f" help:"If true, will replace current config with default config, if file exists."`
}

type ListConfigCmd struct {
}

func (c *ConfigCmd) Run() error {
	return nil
}

func (c *InitConfigCmd) Run() error {
	configPath, err := utils.GetConfigPath()
	if err != nil {
		return err
	}
	if !c.Force {
		_, err = os.Stat(configPath)
		switch {
		case err == nil:
			return fmt.Errorf("config already exists at %s (use --force to replace it)", configPath)
		case !os.IsNotExist(err):
			return fmt.Errorf("check config file %s: %w", configPath, err)
		}
	}

	err = utils.WriteConfigToPath(configPath, utils.DefaultConfig())
	if err != nil {
		return err
	}
	utils.Logger.Infof("Created config at %s", configPath)
	return nil
}

func (c *ListConfigCmd) Run() error {
	configPath, err := utils.GetConfigPath()
	if err != nil {
		return err
	}
	config, err := utils.ReadConfigAsBytes()
	if err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("config does not exist at %s; run `ollagoclip config init` first", configPath)
		}
		return fmt.Errorf("read config %s: %w", configPath, err)
	}
	fmt.Printf("Config: %s\n%s", configPath, config)
	return nil
}
