package agent

import (
	"context"
	"encoding/json"
	"errors"
)

type Runner interface {
	Run(ctx context.Context) (json.RawMessage, error)
}

type DisabledRunner struct{}

func NewDisabledRunner() *DisabledRunner { return &DisabledRunner{} }

func (r *DisabledRunner) Run(ctx context.Context) (json.RawMessage, error) {
	return nil, errors.New("research runner is not configured")
}
