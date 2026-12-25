package worker

import (
	"context"
	"errors"
	"io"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
	"github.com/yzhlove/ideas/compiletest/cube01/task"
)

// createOptions 使用 Task 提供的规格副本，只传递容器执行所需的资源上限。
func createOptions(t *task.Task) runtime.CreateOptions {
	spec := t.Spec()
	opts := runtime.CreateOptions{
		TaskID:      t.Meta().ID,
		Image:       spec.Image,
		Command:     spec.Command,
		Args:        spec.Args,
		Env:         spec.Env,
		CPULimit:    spec.Resources.CPULimit,
		MemoryLimit: spec.Resources.MemoryLimit,
	}
	for _, port := range spec.Ports {
		opts.Ports = append(opts.Ports, runtime.PortMapping(port))
	}
	for _, mount := range spec.Mounts {
		opts.Mounts = append(opts.Mounts, runtime.Mount(mount))
	}
	return opts
}

func (w *Worker) removeContainer(ctx context.Context, containerID string) error {
	err := w.runtime.Remove(ctx, containerID)
	if errors.Is(err, runtime.ErrContainerNotFound) {
		return nil
	}
	return err
}

// Log 按容器 ID 读取日志。调用方负责关闭返回的流。
func (w *Worker) Log(ctx context.Context, containerID string, opts runtime.LogOptions) (io.ReadCloser, error) {
	return w.runtime.Log(ctx, containerID, opts)
}
