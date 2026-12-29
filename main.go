// This is the starting phase of the app
package main

import (
	"bytes"
	"fmt"
	"io"
	"os"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/cmd"
	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"

	"github.com/alecthomas/kong"
	kongtoml "github.com/alecthomas/kong-toml"
	"github.com/charmbracelet/log"
	"github.com/pelletier/go-toml/v2"
)

type Cli struct {
	Version VersionFlag `help:"Show version"`
	Debug   DebugFlag   `help:"Enable debug info"`

	// Do is executed when no subcommand is given.
	Do      cmd.DoCmd     `cmd:"" default:"withargs" help:"Send <prompt> and clipboard content to Ollama" aliases:"exec,ask,run"`
	Config  cmd.ConfigCmd `cmd:"" help:"Interact with default config at $HOME/.OllaClip.toml"`
	Prompts cmd.PromptCmd `cmd:"" help:"Interact with prompts"`
	Systems cmd.SystemCmd `cmd:"" help:"Interact with system prompts"`
}

type VersionFlag bool
type DebugFlag bool

var cli Cli
var version string

// function to print version of product
func (v VersionFlag) BeforeApply() error {
	if version == "" {
		version = "unversioned"
	}
	fmt.Print(version)
	os.Exit(0)
	return nil
}

// if user types --debug
func (v DebugFlag) BeforeApply() error {
	utils.Logger.SetLevel(log.DebugLevel)
	return nil
}

func main() {
	if len(os.Args) < 2 {
		os.Args = append(os.Args, "--help")
	}

	configPath, err := utils.GetConfigPath()
	if err != nil {
		utils.Logger.Error(err)
		os.Exit(1)
	}

	opt := kong.Configuration(cliConfigLoader, configPath)
	parser, err := kong.New(&cli,
		kong.Name("ollagoclip"),
		kong.Description("Sends a prompt and clipboard content to a local Ollama instance."),
		kong.UsageOnError(),
		kong.ConfigureHelp(kong.HelpOptions{Compact: true, NoExpandSubcommands: true, FlagsLast: true}),
		opt,
	)
	if err != nil {
		utils.Logger.Error(err)
		os.Exit(1)
	}
	ctx, err := parser.Parse(os.Args[1:])
	parser.FatalIfErrorf(err)
	err = ctx.Run()
	parser.FatalIfErrorf(err)

}

func cliConfigLoader(r io.Reader) (kong.Resolver, error) {
	var config map[string]any
	if err := toml.NewDecoder(r).Decode(&config); err != nil {
		return nil, err
	}
	delete(config, "prompts")
	delete(config, "systems")
	if host, ok := config["ollama_host"]; ok {
		if _, hasKebabCase := config["ollama-host"]; !hasKebabCase {
			config["ollama-host"] = host
		}
		delete(config, "ollama_host")
	}
	filtered, err := toml.Marshal(config)
	if err != nil {
		return nil, err
	}
	return kongtoml.Loader(bytes.NewReader(filtered))
}
