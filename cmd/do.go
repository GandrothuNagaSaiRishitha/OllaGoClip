package cmd

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
	"github.com/atotto/clipboard"
	"github.com/gen2brain/beeep"
	"github.com/ollama/ollama/api"
)

type DoCmd struct {
	Prompt string `arg:"" help:"Prompt being sent to Ollama"`
	utils.Flags
}

func (c *DoCmd) Run() error {
	oc, err := utils.InitOllamaClient(c.OllamaHost)
	if err != nil {
		return err
	}
	return c.run(oc, systemClipboard{}, os.Stdout, notifyDesktop, func(req *api.GenerateRequest) (string, error) {
		p := utils.InitSpinner(c.Model)
		cancel := p.Start(context.Background())
		defer cancel()
		if !c.Think {
			p.UpdateMessage("Running in no-think mode...")
		}
		response, err := askOllama(oc, req)
		if err != nil {
			p.Stop("Failed")
			return "", err
		}
		p.Stop("Done!")
		return response, nil
	})
}

type clipboardAccess interface {
	ReadAll() (string, error)
	WriteAll(string) error
}

type systemClipboard struct{}

func (systemClipboard) ReadAll() (string, error) {
	return clipboard.ReadAll()
}

func (systemClipboard) WriteAll(text string) error {
	return clipboard.WriteAll(text)
}

func (c *DoCmd) run(oc utils.OllamaClient, clip clipboardAccess, stdout io.Writer, notify func() error, generate func(*api.GenerateRequest) (string, error)) error {
	prompt := c.Prompt
	if strings.TrimSpace(prompt) == "" {
		return fmt.Errorf("prompt must not be empty")
	}
	system := c.System
	if c.Expand {
		expandedPrompt, err := utils.ExpandPromptFromToml(prompt)
		if err != nil {
			return fmt.Errorf("expand prompt: %w", err)
		}
		if expandedPrompt != prompt {
			utils.Logger.Infof(`Expanded prompt to: "%s"`, expandedPrompt)
		}
		prompt = expandedPrompt

		if system != "" {
			expandedSystem, err := utils.ExpandSystemFromToml(system)
			if err != nil {
				return fmt.Errorf("expand system prompt: %w", err)
			}
			if expandedSystem != system {
				utils.Logger.Infof(`Expanded system prompt to: "%s"`, expandedSystem)
			}
			system = expandedSystem
		}
	}

	content, err := readClipboard(clip)
	if err != nil {
		return err
	}
	utils.Logger.Debugf("Clipboard content: %s", content)

	req := buildGenerateRequest(oc.Version, prompt, content, c.Model, c.Think, system)
	response, err := generate(req)
	if err != nil {
		return err
	}
	response = trimResponse(response)
	return postResponseActions(response, c, clip, stdout, notify)
}

func boolPointer(b bool) *bool {
	return &b
}

func buildGenerateRequest(version, prompt, content, model string, think bool, system string) *api.GenerateRequest {
	req := &api.GenerateRequest{
		Model:  model,
		Prompt: preparePrompt(version, prompt, content, think),
		System: system,
		Stream: boolPointer(false),
	}
	if supportsThink(version) {
		req.Think = &api.ThinkValue{Value: think}
	}
	return req
}

func askOllama(ollamaClient utils.OllamaClient, req *api.GenerateRequest) (string, error) {
	var response string
	received := false
	err := ollamaClient.Client.Generate(context.Background(), req, func(resp api.GenerateResponse) error {
		response = resp.Response
		received = true
		return nil
	})
	if err != nil {
		return "", fmt.Errorf("Ollama generation failed for model %q: %w; verify Ollama is running and pull the model with `ollama pull %s`", req.Model, err, req.Model)
	}
	if !received {
		return "", fmt.Errorf("Ollama returned no response for model %q", req.Model)
	}
	utils.Logger.Debugf("Response: %s", response)
	return response, nil
}

func preparePrompt(version, prompt, content string, think bool) string {
	if !think && !supportsThink(version) {
		prompt = "/no_think " + prompt
	}
	return fmt.Sprintf("Prompt: %s\nContent: %s", prompt, content)
}

func supportsThink(version string) bool {
	parts := strings.Split(strings.TrimPrefix(version, "v"), ".")
	if len(parts) < 3 {
		return false
	}
	major, errMajor := strconv.Atoi(parts[0])
	minor, errMinor := strconv.Atoi(parts[1])
	patch, errPatch := strconv.Atoi(strings.SplitN(parts[2], "-", 2)[0])
	if errMajor != nil || errMinor != nil || errPatch != nil {
		return false
	}
	return major > 0 || minor > 9 || (minor == 9 && patch >= 0)
}

func postResponseActions(response string, c *DoCmd, clip clipboardAccess, stdout io.Writer, notify func() error) error {
	if !c.Silent {
		if _, err := fmt.Fprintln(stdout, response); err != nil {
			return fmt.Errorf("write response to stdout: %w", err)
		}
	}
	if c.Replace {
		if err := clip.WriteAll(response); err != nil {
			return fmt.Errorf("copy response to clipboard: %w", err)
		}
	}
	if c.Notify {
		if err := notify(); err != nil {
			return fmt.Errorf("send desktop notification: %w", err)
		}
	}
	return nil
}

func trimResponse(response string) string {
	res := strings.Replace(response, "<think>", "", 1)
	res = strings.Replace(res, "</think>", "", 1)
	res = strings.TrimSpace(res)

	return res
}

func readClipboard(clip clipboardAccess) (string, error) {
	clipContent, err := clip.ReadAll()
	if err != nil {
		return "", fmt.Errorf("read clipboard text: %w; copy text to the clipboard and try again", err)
	}

	content := strings.TrimSpace(clipContent)
	if content == "" {
		return "", fmt.Errorf("clipboard is empty; copy text to the clipboard and try again")
	}
	return content, nil
}

func notifyDesktop() error {
	return beeep.Notify("OllaGoClip", "Finished!", "")
}
