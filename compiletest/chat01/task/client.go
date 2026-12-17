package task

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/moby/moby/api/pkg/stdcopy"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type Docker struct {
	Client *client.Client
	Config Config
}

type DockerResult struct {
	Error       error
	Action      string
	ContainerID string
	Result      string
}

func NewDocker(config Config) *Docker {
	cli, err := client.New(client.FromEnv, client.WithUserAgent("test-docker-agent"))
	if err != nil {
		log.Fatal(err)
	}
	return &Docker{
		Client: cli,
		Config: config,
	}
}

func (d *Docker) Run() DockerResult {

	reader, err := d.Client.ImagePull(context.Background(), d.Config.Image, client.ImagePullOptions{})
	if err != nil {
		log.Printf("Failed to pull image: %s", err)
		return DockerResult{Error: err}
	}

	for key, err := range reader.JSONMessages(context.Background()) {
		if err != nil {
			log.Printf("Failed to pull image: %s", err)
			return DockerResult{Error: err}
		}
		fmt.Printf("Progress:ID:%v Stream:%v Status:%v Progress:%v/%v \n ", key.ID, key.Stream, key.Status, key.Progress.Current, key.Progress.Total)
	}

	created, err := d.Client.ContainerCreate(context.Background(), client.ContainerCreateOptions{
		Config: &container.Config{
			Env:          d.Config.Env,
			ExposedPorts: d.Config.ExportedPorts,
			Tty:          false,
		},
		HostConfig: &container.HostConfig{
			RestartPolicy:   container.RestartPolicy{Name: container.RestartPolicyMode(d.Config.RestartPolicy)},
			Resources:       container.Resources{Memory: d.Config.Memory},
			PublishAllPorts: true,
		},
		Name:  d.Config.Name,
		Image: d.Config.Image,
	})

	if err != nil {
		log.Printf("Failed to create container: %s", err)
		return DockerResult{Error: err}
	}

	if _, err = d.Client.ContainerStart(context.Background(), created.ID, client.ContainerStartOptions{}); err != nil {
		log.Printf("Failed to start container: %s", err)
		return DockerResult{Error: err}
	}

	logs, err := d.Client.ContainerLogs(context.Background(), created.ID, client.ContainerLogsOptions{
		ShowStdout: true,
		ShowStderr: true,
	})
	if err != nil {
		log.Printf("Failed to get container logs: %s", err)
		return DockerResult{Error: err}
	}
	defer logs.Close()

	if _, err = stdcopy.StdCopy(os.Stdout, os.Stderr, logs); err != nil {
		return DockerResult{Error: fmt.Errorf("failed to read container logs: %w", err)}
	}
	return DockerResult{
		Action:      "started",
		ContainerID: created.ID,
		Result:      "success",
	}
}

func (d *Docker) Stop(id string) DockerResult {
	_, err := d.Client.ContainerStop(context.Background(), id, client.ContainerStopOptions{})
	if err != nil {
		return DockerResult{Error: err}
	}

	_, err = d.Client.ContainerRemove(context.Background(), id, client.ContainerRemoveOptions{
		RemoveVolumes: true,
		RemoveLinks:   false,
		Force:         false,
	})
	if err != nil {
		return DockerResult{Error: err}
	}
	return DockerResult{Action: "stopped", ContainerID: id, Result: "success"}
}
