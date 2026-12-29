package utils

import (
	"context"
	"fmt"
	"os"

	"github.com/ollama/ollama/api"
)

type OllamaAPI interface {
	Version(context.Context) (string, error)
	Generate(context.Context, *api.GenerateRequest, api.GenerateResponseFunc) error
}

type OllamaClient struct {
	Client  OllamaAPI
	Version string
}

func InitOllamaClient(ollamaHost string) (OllamaClient, error) {
	err := os.Setenv("OLLAMA_HOST", ollamaHost)
	if err != nil {
		return OllamaClient{}, fmt.Errorf("set Ollama host: %w", err)
	}
	client, err := api.ClientFromEnvironment()
	if err != nil {
		return OllamaClient{}, fmt.Errorf("configure Ollama client for %q: %w", ollamaHost, err)
	}

	ctx := context.Background()
	version, err := client.Version(ctx)
	if err != nil {
		return OllamaClient{}, fmt.Errorf("cannot reach Ollama at %q: %w; start Ollama and verify the host", ollamaHost, err)
	}
	oc := OllamaClient{Client: client, Version: version}

	return oc, nil
}
