package cmd

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/GandrothuNagaSaiRishitha/OllaGoClip/utils"
	"github.com/ollama/ollama/api"
)

type testClipboard struct {
	text     string
	readErr  error
	writeErr error
	written  string
}

type testOllamaAPI struct {
	response    string
	generateErr error
	noResponse  bool
	request     *api.GenerateRequest
}

func (c *testOllamaAPI) Version(context.Context) (string, error) {
	return "0.9.1", nil
}

func (c *testOllamaAPI) Generate(_ context.Context, req *api.GenerateRequest, callback api.GenerateResponseFunc) error {
	c.request = req
	if c.generateErr != nil {
		return c.generateErr
	}
	if c.noResponse {
		return nil
	}
	return callback(api.GenerateResponse{Response: c.response})
}

func (c *testClipboard) ReadAll() (string, error) {
	return c.text, c.readErr
}

func (c *testClipboard) WriteAll(text string) error {
	if c.writeErr != nil {
		return c.writeErr
	}
	c.written = text
	return nil
}

func TestBuildGenerateRequestCombinesPromptAndClipboard(t *testing.T) {
	req := buildGenerateRequest("0.9.1", "explain", "clipboard text", "qwen3:0.6b", true, "Be concise.")
	if req.Model != "qwen3:0.6b" || req.System != "Be concise." {
		t.Fatalf("unexpected request fields: %#v", req)
	}
	if req.Prompt != "Prompt: explain\nContent: clipboard text" {
		t.Errorf("request prompt = %q", req.Prompt)
	}
	if req.Stream == nil || *req.Stream {
		t.Error("request should disable streaming")
	}
	if req.Think == nil || !req.Think.Bool() {
		t.Error("request should enable thinking")
	}
}

func TestBuildGenerateRequestAddsNoThinkOnlyForOlderServers(t *testing.T) {
	old := buildGenerateRequest("0.8.2", "explain", "text", "model", false, "")
	newer := buildGenerateRequest("0.9.1", "explain", "text", "model", false, "")
	if !strings.Contains(old.Prompt, "/no_think") {
		t.Errorf("older server prompt missing no-think instruction: %q", old.Prompt)
	}
	if old.Think != nil {
		t.Error("older server request should omit the unsupported think field")
	}
	if strings.Contains(newer.Prompt, "/no_think") {
		t.Errorf("newer server prompt unexpectedly contains no-think instruction: %q", newer.Prompt)
	}
	if newer.Think == nil || newer.Think.Bool() {
		t.Error("newer server request should set thinking to false")
	}
}

func TestAskOllamaUsesClientAndReportsGenerationFailures(t *testing.T) {
	req := &api.GenerateRequest{Model: "missing-model", Prompt: "question"}
	apiClient := &testOllamaAPI{response: "answer"}
	response, err := askOllama(utils.OllamaClient{Client: apiClient}, req)
	if err != nil || response != "answer" || apiClient.request != req {
		t.Fatalf("askOllama() = %q, %v; request = %#v", response, err, apiClient.request)
	}

	apiClient.generateErr = errors.New("model not found")
	if _, err := askOllama(utils.OllamaClient{Client: apiClient}, req); err == nil || !strings.Contains(err.Error(), "ollama pull missing-model") {
		t.Fatalf("generation failure should suggest pulling the model, got %v", err)
	}

	apiClient.generateErr = nil
	apiClient.noResponse = true
	if _, err := askOllama(utils.OllamaClient{Client: apiClient}, req); err == nil || !strings.Contains(err.Error(), "no response") {
		t.Fatalf("missing response callback error = %v", err)
	}
}

func TestRunExpandsPromptAndSystemAndAppliesOutputFlags(t *testing.T) {
	home := t.TempDir()
	t.Setenv("USERPROFILE", home)
	t.Setenv("HOME", home)
	config := utils.ConfigToml{
		Flags:   utils.Flags{Model: "test-model"},
		Prompts: utils.Prompts{Entries: map[string]string{"short": "Expanded user prompt"}},
		Systems: utils.Systems{Entries: map[string]string{"role": "Expanded system prompt"}},
	}
	if err := utils.WriteConfig(config); err != nil {
		t.Fatal(err)
	}

	clip := &testClipboard{text: " clipboard payload "}
	var output strings.Builder
	var captured *api.GenerateRequest
	cmd := &DoCmd{
		Prompt: "short",
		Flags: utils.Flags{
			Expand:  true,
			Silent:  true,
			Replace: true,
			Model:   "test-model",
			System:  "role",
		},
	}
	err := cmd.run(utils.OllamaClient{Version: "0.9.1"}, clip, &output, func() error { return nil }, func(req *api.GenerateRequest) (string, error) {
		captured = req
		return "  completed response  ", nil
	})
	if err != nil {
		t.Fatalf("run() error = %v", err)
	}
	if captured == nil || captured.Prompt != "Prompt: Expanded user prompt\nContent: clipboard payload" || captured.System != "Expanded system prompt" {
		t.Fatalf("unexpected generate request: %#v", captured)
	}
	if output.Len() != 0 {
		t.Errorf("silent mode wrote stdout: %q", output.String())
	}
	if clip.written != "completed response" {
		t.Errorf("clipboard response = %q", clip.written)
	}
}

func TestRunWithoutExpandKeepsPromptAndSystemLiteral(t *testing.T) {
	clip := &testClipboard{text: "clipboard"}
	cmd := &DoCmd{Prompt: "short", Flags: utils.Flags{Model: "test", System: "role"}}
	var captured *api.GenerateRequest
	err := cmd.run(utils.OllamaClient{Version: "0.9.1"}, clip, &strings.Builder{}, func() error { return nil }, func(req *api.GenerateRequest) (string, error) {
		captured = req
		return "done", nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if captured.Prompt != "Prompt: short\nContent: clipboard" || captured.System != "role" {
		t.Fatalf("expand-disabled request changed shorthand: %#v", captured)
	}
}

func TestPostResponseActionsPrintsAndSurfacesClipboardErrors(t *testing.T) {
	clip := &testClipboard{}
	var output strings.Builder
	cmd := &DoCmd{}
	if err := postResponseActions("answer", cmd, clip, &output, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	if output.String() != "answer\n" {
		t.Errorf("stdout = %q", output.String())
	}

	cmd.Replace = true
	clip.writeErr = errors.New("clipboard unavailable")
	if err := postResponseActions("answer", cmd, clip, &output, func() error { return nil }); err == nil || !strings.Contains(err.Error(), "copy response") {
		t.Fatalf("expected clipboard write error, got %v", err)
	}

	cmd.Replace = false
	cmd.Notify = true
	if err := postResponseActions("answer", cmd, clip, &output, func() error { return fmt.Errorf("notify failed") }); err == nil || !strings.Contains(err.Error(), "notification") {
		t.Fatalf("expected notification error, got %v", err)
	}
}

func TestReadClipboardRejectsEmptyAndReturnsReadErrors(t *testing.T) {
	if _, err := readClipboard(&testClipboard{text: " \r\n "}); err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("empty clipboard error = %v", err)
	}
	if _, err := readClipboard(&testClipboard{readErr: errors.New("unsupported clipboard data")}); err == nil || !strings.Contains(err.Error(), "copy text") {
		t.Fatalf("clipboard read error = %v", err)
	}
}

func TestRunRejectsEmptyPromptBeforeCallingOllama(t *testing.T) {
	called := false
	err := (&DoCmd{}).run(utils.OllamaClient{}, &testClipboard{text: "text"}, &strings.Builder{}, nil, func(*api.GenerateRequest) (string, error) {
		called = true
		return "", nil
	})
	if err == nil || !strings.Contains(err.Error(), "prompt must not be empty") {
		t.Fatalf("empty prompt error = %v", err)
	}
	if called {
		t.Fatal("empty prompt called Ollama generator")
	}
}
