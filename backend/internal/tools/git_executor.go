package tools

import (
	"context"
	"encoding/json"
	"os/exec"
)

type GitExecutor struct{}

func NewGitExecutor() *GitExecutor {
	return &GitExecutor{}
}

func (g *GitExecutor) ExecuteStep(ctx context.Context, step Step) (StepResult, error) {
	switch step.Type {
	case "git.commit":
		msg := step.Args["message"].(string)
		cmd := exec.CommandContext(ctx, "git", "add", ".")
		_ = cmd.Run()
		cmd = exec.CommandContext(ctx, "git", "commit", "-m", msg)
		err := cmd.Run()
		if err != nil {
			return StepResult{Ok: false, Error: err.Error()}, nil
		}
		out, _ := json.Marshal(map[string]string{"status": "committed"})
		return StepResult{Ok: true, Output: out}, nil
	}
	return StepResult{Ok: false, Error: "unknown git step"}, nil
}
