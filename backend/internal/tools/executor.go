package tools

import "context"

type StepResult struct {
	Ok     bool
	Output []byte
	Error  string
}

type Step struct {
	Type string
	Args map[string]any
}

type Executor interface {
	ExecuteStep(ctx context.Context, step Step) (StepResult, error)
}
