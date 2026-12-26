package agent

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type Runner interface {
	Run(ctx context.Context) (json.RawMessage, error)
}

type PromptRunner interface {
	RunPrompt(ctx context.Context, prompt string) (json.RawMessage, error)
}

type ClaudeAgentRunner struct {
	Script   string
	BaseURL  string
	APIKey   string
	Model    string
	MaxTurns int
	Prompt   string
}

func NewClaudeAgentRunner(script, baseURL, apiKey, model string, maxTurns int) *ClaudeAgentRunner {
	return &ClaudeAgentRunner{Script: script, BaseURL: baseURL, APIKey: apiKey, Model: model, MaxTurns: maxTurns}
}

func (r *ClaudeAgentRunner) Run(ctx context.Context) (json.RawMessage, error) {
	output, err := r.RunPrompt(ctx, r.prompt())
	if err != nil {
		return nil, err
	}
	var parsed []json.RawMessage
	if err := json.Unmarshal(output, &parsed); err != nil {
		return nil, fmt.Errorf("claude agent sdk returned invalid JSON: %w", err)
	}
	return output, nil
}

func (r *ClaudeAgentRunner) RunPrompt(ctx context.Context, prompt string) (json.RawMessage, error) {
	if strings.TrimSpace(r.APIKey) == "" {
		return nil, errors.New("TOKENDANCE_API_KEY is required")
	}
	if strings.TrimSpace(r.BaseURL) == "" {
		return nil, errors.New("TOKENDANCE_BASE_URL is required")
	}
	if strings.TrimSpace(r.Script) == "" {
		return nil, errors.New("AGENT_SCRIPT is required")
	}

	script, err := filepath.Abs(r.Script)
	if err != nil {
		return nil, fmt.Errorf("resolve agent script: %w", err)
	}
	command := exec.CommandContext(ctx, "node", script)
	command.Stdin = strings.NewReader(prompt)
	command.Env = append(os.Environ(),
		"ANTHROPIC_BASE_URL="+strings.TrimRight(r.BaseURL, "/"),
		"ANTHROPIC_API_KEY="+r.APIKey,
		"ANTHROPIC_TARGET_MODEL="+r.model(),
		// The Agent SDK accepts a Claude alias and resolves this built-in alias
		// to the configured gateway model before making the Anthropic request.
		"ANTHROPIC_SDK_MODEL=sonnet",
		"ANTHROPIC_DEFAULT_SONNET_MODEL="+r.model(),
		"CLAUDE_CODE_DISABLE_NONESSENTIAL_TRAFFIC=1",
		fmt.Sprintf("AGENT_MAX_TURNS=%d", r.maxTurns()),
		fmt.Sprintf("AGENT_TIMEOUT_SECONDS=%d", 240),
	)
	output, err := command.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			message := strings.TrimSpace(string(exitErr.Stderr))
			if message != "" {
				return nil, fmt.Errorf("claude agent sdk: %s", message)
			}
		}
		return nil, fmt.Errorf("claude agent sdk: %w", err)
	}
	return json.RawMessage(output), nil
}

func (r *ClaudeAgentRunner) prompt() string {
	if strings.TrimSpace(r.Prompt) != "" {
		return r.Prompt
	}
	return DefaultResearchPrompt()
}

func (r *ClaudeAgentRunner) model() string {
	if strings.TrimSpace(r.Model) == "" {
		return "deepseek-v4.1-flash-1017"
	}
	return r.Model
}

func (r *ClaudeAgentRunner) maxTurns() int {
	if r.MaxTurns <= 0 {
		return 8
	}
	return r.MaxTurns
}
