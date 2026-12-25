package docker

import (
	"errors"
	"fmt"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

var (
	ErrInvalidTimeout = errors.New("docker: invalid timeout")
	ErrTaskIDRequired = errors.New("docker: task ID is required")
	ErrInvalidLimit   = errors.New("docker: invalid CPU or memory limit")
	ErrInvalidPort    = errors.New("docker: expected nonzero host and container ports with TCP or UDP")
	ErrInvalidMount   = errors.New("docker: bind mount paths must be absolute")
	ErrInvalidTail    = errors.New("docker: log tail cannot be negative")
	ErrUnmanaged      = errors.New("docker: container is not managed by cube")
)

func engineError(err error) error {
	if client.IsErrConnectionFailed(err) || errdefs.IsUnavailable(err) {
		return fmt.Errorf("%w: %w", runtime.ErrRuntimeUnavailable, err)
	}
	return err
}

func containerError(err error) error {
	if errdefs.IsNotFound(err) {
		return fmt.Errorf("%w: %w", runtime.ErrContainerNotFound, err)
	}
	return engineError(err)
}
