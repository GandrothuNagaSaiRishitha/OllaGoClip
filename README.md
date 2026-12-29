# OllaGoClip

OllaGoClip is a Windows-first, local CLI for sending clipboard text and a prompt
to an Ollama model. It is a one-shot command-line application: copy text,
provide an instruction, and choose whether the response is printed, copied back
to the clipboard, or both.

> **Initial CLI release: v0.1.0**

## Project at a glance

<p align="center">
  <img src="docs/ollagoclip-architecture.svg" alt="OllaGoClip v0.1.0 architecture diagram" width="100%">
</p>

The architecture above shows the current v0.1.0 boundary: an explicit CLI
invocation reads clipboard text, applies optional TOML configuration, calls
Ollama, and prints or writes the response. It does not yet provide terminal
selection capture or a right-click integration.

<p align="center">
  <img src="docs/ollagoclip-flow.svg" alt="OllaGoClip v0.1.0 request flow diagram" width="100%">
</p>

## Release scope

This release provides the working clipboard-to-Ollama CLI workflow:

- Sends a prompt and non-empty clipboard text to Ollama.
- Uses the local Ollama API and a configurable model/server.
- Prints responses to stdout.
- Copies responses back to the clipboard with `--replace`.
- Suppresses stdout with `--silent`.
- Supports prompt and system-prompt shorthand expansion from TOML.
- Creates, lists, adds, replaces, and removes TOML prompt/system entries.
- Provides optional desktop notifications.
- Reports missing configuration, empty clipboard content, unreachable Ollama
  servers, generation failures, and clipboard write failures.

This release **does not** add terminal right-click integration, terminal text
selection capture, global hotkeys, a tray application, or a persistent daemon.
Those features require separate Windows terminal integration and are not
included in v0.1.0.

## Requirements

- Windows, for the tested clipboard and notification behavior.
- Go 1.26.12 or newer for building from source.
- A running Ollama instance.
- An installed Ollama model. The default is `qwen3:0.6b`.
- Text copied to the system clipboard before running the default `do` command.

Install the default model:

```powershell
ollama pull qwen3:0.6b
ollama list
```

## Install and build

Clone the repository and build the executable:

```powershell
git clone https://github.com/GandrothuNagaSaiRishitha/OllaGoClip.git
cd OllaGoClip
go mod tidy
go build -o ollagoclip.exe .
```

Run directly from source:

```powershell
go run . --help
```

## Quick start

Initialize the configuration:

```powershell
.\ollagoclip.exe config init
```

Copy text to the clipboard, then ask Ollama:

```powershell
"OllaGoClip sends clipboard text to Ollama with a prompt." | Set-Clipboard
.\ollagoclip.exe "Explain this in one sentence"
```

Print and copy the response back to the clipboard:

```powershell
.\ollagoclip.exe "Summarize the clipboard in exactly one sentence" --replace
Get-Clipboard
```

Suppress response printing and only replace the clipboard:

```powershell
.\ollagoclip.exe "Summarize the clipboard" --replace --silent
Get-Clipboard
```

## Commands

### `do`

The default command is `do`; `exec`, `ask`, and `run` are aliases.

```powershell
.\ollagoclip.exe "Explain the clipboard content"
.\ollagoclip.exe do "Find the likely cause of this error" --model qwen2.5:3b
.\ollagoclip.exe "Review this code" --replace --notify
```

The selected prompt is combined with the clipboard text before it is sent to
Ollama.

| Option | Default | Description |
| --- | --- | --- |
| `-m`, `--model` | `qwen3:0.6b` | Ollama model to use. |
| `--ollama-host` | `127.0.0.1:11434` | Ollama server host. |
| `-t`, `--think` | `false` | Request thinking where supported. Older Ollama versions receive `/no_think` when disabled. |
| `-s`, `--silent` | `false` | Suppress response output to stdout. |
| `-r`, `--replace` | `false` | Copy the response back to the clipboard. |
| `-n`, `--notify` | `false` | Show a desktop notification after completion. |
| `-e`, `--expand` | `false` | Expand prompt and system-prompt shorthands from config. |
| `--system` | empty | System prompt to send to Ollama. |

`OLLAMA_HOST` can override the default host. The clipboard must contain
non-empty text. Ollama model availability and response quality depend on the
model you install and the Ollama server you configure.

### Configuration

The configuration file is `$HOME/.OllaClip.toml`.

```powershell
.\ollagoclip.exe config init
.\ollagoclip.exe config init --force
.\ollagoclip.exe config list
```

Example:

```toml
think = false
silent = false
replace = false
model = 'qwen3:0.6b'
notify = false
expand = false
system = ''
ollama_host = '127.0.0.1:11434'

[prompts]
example = 'Summarize the clipboard content in a few clear sentences.'

[systems]
concise = 'Respond clearly and concisely.'
```

### Prompt shorthands

```powershell
.\ollagoclip.exe prompts list
.\ollagoclip.exe prompts add summarize "Summarize the clipboard content"
.\ollagoclip.exe prompts add summarize "Give a short summary" --force
.\ollagoclip.exe prompts remove summarize
```

### System-prompt shorthands

```powershell
.\ollagoclip.exe systems list
.\ollagoclip.exe systems add concise "Respond clearly and concisely."
.\ollagoclip.exe systems add concise "Give a brief answer." --force
.\ollagoclip.exe systems remove concise
```

Use a shorthand with expansion enabled:

```powershell
.\ollagoclip.exe example --expand
.\ollagoclip.exe "Review this" --system concise --expand
```

The CLI creates a default config when prompted by prompt/system add operations
if no config exists. Duplicate keys require `--force`; removing an unknown key
returns an error.

## Help

```powershell
.\ollagoclip.exe --help
.\ollagoclip.exe do --help
.\ollagoclip.exe config --help
.\ollagoclip.exe prompts --help
.\ollagoclip.exe systems --help
```

## Development

Run formatting, tests, static analysis, and build:

```powershell
gofmt -w .\main.go .\cmd\*.go .\utils\*.go
go test -v ./...
go vet ./...
go build -o ollagoclip.exe .
```

Tests cover config initialization/read/write, prompt/system shorthand
expansion, request construction, Ollama response handling, clipboard state,
silent output, and output replacement.

## Privacy and security

Clipboard text is sent to the Ollama host configured in the CLI. Keep it local
by using `127.0.0.1:11434` or otherwise trust and secure any remote Ollama host.
Review copied text before sending it, and do not send secrets or confidential
code to an untrusted remote endpoint.

## Future Advancements proposed for next version

- This v0.1.0 CLI is invoked explicitly from a terminal or PowerShell.
- It does not detect terminal selections or add a right-click menu.
- It does not contain a global hotkey or tray application.
- Windows clipboard behavior and desktop notifications are required for the
  corresponding features.
- Model quality and generation repetition are Ollama/model behavior, not
  guarantees made by OllaGoClip.
  All these limitations will be addressed to to best of my level in further versions.
## License

Add a license file before distributing or publishing reusable releases.
