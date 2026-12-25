package docker

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

var (
	_ runtime.Runtime      = (*DockerRuntime)(nil)
	_ runtime.ImageService = (*DockerRuntime)(nil)
)

// New 从环境读取连接配置。引擎暂时不可用时仍允许 Worker 注册。
func New(config Config) (*DockerRuntime, error) {
	if err := config.setDefaults(); err != nil {
		return nil, err
	}
	d := &DockerRuntime{config: config}
	images, err := runtime.NewImageManager(config.ImageManagerConfig, d)
	if err != nil {
		return nil, err
	}
	cli, err := client.New(client.FromEnv, client.WithHTTPResponseHook(recordStopResponse))
	if err != nil {
		return nil, err
	}
	d.client, d.images = cli, images
	return d, nil
}

func (c *Config) setDefaults() error {
	c.ListTimeout = cmp.Or(c.ListTimeout, 5*time.Second)
	c.ImageReadyTimeout = cmp.Or(c.ImageReadyTimeout, 5*time.Second)
	c.PullTimeout = cmp.Or(c.PullTimeout, 5*time.Minute)
	c.CreateTimeout = cmp.Or(c.CreateTimeout, 30*time.Second)
	c.StartTimeout = cmp.Or(c.StartTimeout, 30*time.Second)
	c.StopTimeout = cmp.Or(c.StopTimeout, 10*time.Second)
	c.StopRequestTimeout = cmp.Or(c.StopRequestTimeout, c.StopTimeout+5*time.Second)
	c.RemoveTimeout = cmp.Or(c.RemoveTimeout, 10*time.Second)
	c.LogTimeout = cmp.Or(c.LogTimeout, 30*time.Second)
	if min(c.ListTimeout, c.ImageReadyTimeout, c.CreateTimeout, c.StartTimeout,
		c.StopTimeout, c.RemoveTimeout, c.LogTimeout) < 0 || c.StopRequestTimeout <= c.StopTimeout {
		return ErrInvalidTimeout
	}
	return nil
}

func (d *DockerRuntime) Close() error {
	return d.client.Close()
}

// Podman 的部分版本在兼容 API 中还会返回原生状态名。
func containerState(state container.ContainerState) runtime.ContainerState {
	switch state {
	case "configured":
		return runtime.ContainerCreated
	case "stopped":
		return runtime.ContainerExited
	default:
		return runtime.ContainerState(state)
	}
}

func (d *DockerRuntime) List(ctx context.Context) ([]runtime.Container, error) {
	ctx, cancel := context.WithTimeout(ctx, d.config.ListTimeout)
	defer cancel()
	items, err := d.client.ContainerList(ctx, client.ContainerListOptions{
		All: true, Filters: make(client.Filters).Add("label", runtime.TaskIDLabel),
	})
	if err != nil {
		return nil, engineError(err)
	}
	result := make([]runtime.Container, 0, len(items.Items))
	for _, item := range items.Items {
		taskID := item.Labels[runtime.TaskIDLabel]
		if taskID == "" {
			continue
		}
		c := runtime.Container{ID: item.ID, TaskID: taskID, ImageID: item.ImageID, State: containerState(item.State)}
		// List 的摘要没有退出码，不能从供人阅读的 Status 文本推断。
		if c.State == runtime.ContainerExited || c.ImageID == "" {
			info, err := d.inspect(ctx, c.ID)
			if err != nil {
				return nil, err
			}
			c.ImageID = info.Image
			c.State = containerState(info.State.Status)
			if c.State == runtime.ContainerExited {
				c.ExitCode = info.State.ExitCode
			}
		}
		result = append(result, c)
	}
	return result, nil
}

func (d *DockerRuntime) inspect(ctx context.Context, id string) (container.InspectResponse, error) {
	res, err := d.client.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if err != nil {
		return container.InspectResponse{}, containerError(err)
	}
	c := res.Container
	if c.Config == nil || c.Config.Labels[runtime.TaskIDLabel] == "" {
		return container.InspectResponse{}, ErrUnmanaged
	}
	if c.State == nil || c.ID == "" {
		return container.InspectResponse{}, fmt.Errorf("%w: incomplete inspect response for %s", runtime.ErrRuntimeUnavailable, id)
	}
	return c, nil
}

func (d *DockerRuntime) Start(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, d.config.StartTimeout)
	defer cancel()
	c, err := d.inspect(ctx, id)
	if err != nil {
		return err
	}
	switch containerState(c.State.Status) {
	case runtime.ContainerRunning:
		return nil
	case runtime.ContainerExited:
		return runtime.ErrContainerAlreadyExited
	case runtime.ContainerCreated:
		_, err = d.client.ContainerStart(ctx, c.ID, client.ContainerStartOptions{})
		return containerError(err)
	default:
		return fmt.Errorf("%w: cannot start container in state %s", runtime.ErrUnsupported, c.State.Status)
	}
}

// SDK 将 204、304 都视为成功。按请求记录 304，避免并发 Stop 之间共享结果。
func recordStopResponse(resp *http.Response) {
	if resp.Request != nil && resp.StatusCode == http.StatusNotModified {
		if stopped, ok := resp.Request.Context().Value(stopResponseKey{}).(*bool); ok {
			*stopped = true
		}
	}
}

func (d *DockerRuntime) Stop(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, d.config.StopRequestTimeout)
	defer cancel()
	c, err := d.inspect(ctx, id)
	if err != nil {
		return err
	}
	switch containerState(c.State.Status) {
	case runtime.ContainerExited:
		return runtime.ErrContainerAlreadyExited
	case runtime.ContainerRunning:
	default:
		return fmt.Errorf("%w: cannot stop container in state %s", runtime.ErrUnsupported, c.State.Status)
	}
	var alreadyStopped bool
	ctx = context.WithValue(ctx, stopResponseKey{}, &alreadyStopped)
	seconds := int(math.Ceil(d.config.StopTimeout.Seconds()))
	_, err = d.client.ContainerStop(ctx, c.ID, client.ContainerStopOptions{Timeout: &seconds})
	if err != nil {
		return containerError(err)
	}
	if alreadyStopped {
		return runtime.ErrContainerAlreadyExited
	}
	return nil
}

func (d *DockerRuntime) Remove(ctx context.Context, id string) error {
	ctx, cancel := context.WithTimeout(ctx, d.config.RemoveTimeout)
	defer cancel()
	c, err := d.inspect(ctx, id)
	if err == nil {
		if c.State.Running {
			return runtime.ErrContainerAlreadyRunning
		}
		_, err = d.client.ContainerRemove(ctx, c.ID, client.ContainerRemoveOptions{})
		err = containerError(err)
	}
	if errors.Is(err, runtime.ErrContainerNotFound) {
		return nil
	}
	return err
}
