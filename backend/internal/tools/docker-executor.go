package tools

import (
	"context"

	"encoding/json"

	"github.com/docker/docker/api/types/container"
	containerTypes "github.com/docker/docker/api/types/container"
	"github.com/docker/docker/client"
)

type DockerExecutor struct {
	Cli *client.Client
}

func NewDockerExecutor() (*DockerExecutor, error) {
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return nil, err
	}
	return &DockerExecutor{Cli: cli}, nil
}

func (d *DockerExecutor) ExecuteStep(ctx context.Context, step Step) (StepResult, error) {
	switch step.Type {
	case "docker.list":
		// containers, err := d.Cli.ContainerList(ctx, types.Contain)
		containers, err := d.Cli.ContainerList(ctx, containerTypes.ListOptions{})

		if err != nil {
			return StepResult{Ok: false, Error: err.Error()}, nil
		}
		b, _ := json.Marshal(containers)
		return StepResult{Ok: true, Output: b}, nil

	case "docker.restart":
		id := step.Args["id"].(string)
		err := d.Cli.ContainerRestart(ctx, id, container.StopOptions{})
		if err != nil {
			return StepResult{Ok: false, Error: err.Error()}, nil
		}
		return StepResult{Ok: true}, nil
	}
	return StepResult{Ok: false, Error: "unknown docker step"}, nil
}
