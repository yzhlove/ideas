package docker

import (
	"context"
	"fmt"
	"math"
	"net/netip"
	"path"
	"strconv"
	"strings"

	"github.com/containerd/errdefs"
	"github.com/distribution/reference"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

func (d *DockerRuntime) Create(ctx context.Context, opts runtime.CreateOptions) error {
	c, err := createOptions(opts)
	if err != nil {
		return err
	}
	if found, err := d.hasTaskContainer(ctx, opts.TaskID); err != nil || found {
		return err
	}
	if err := d.images.EnsureImage(ctx, c.Image); err != nil {
		return err
	}

	// 镜像下载有独立超时，创建请求从这里开始计时。
	ctx, cancel := context.WithTimeout(ctx, d.config.CreateTimeout)
	defer cancel()
	_, err = d.client.ContainerCreate(ctx, c)
	switch {
	case errdefs.IsConflict(err):
		// 另一条并发请求可能已成功创建同一个任务。不能仅凭名称复用。
		existing, inspectErr := d.client.ContainerInspect(ctx, c.Name, client.ContainerInspectOptions{})
		if inspectErr == nil && existing.Container.Config != nil &&
			existing.Container.Config.Labels[runtime.TaskIDLabel] == opts.TaskID {
			return nil
		}
		return fmt.Errorf("%w: %w", runtime.ErrContainerAlreadyExists, err)
	case errdefs.IsNotFound(err):
		return fmt.Errorf("%w: %w", runtime.ErrImageNotFound, err)
	default:
		return engineError(err)
	}
}

func (d *DockerRuntime) hasTaskContainer(ctx context.Context, taskID string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, d.config.ListTimeout)
	defer cancel()
	list, err := d.client.ContainerList(ctx, client.ContainerListOptions{
		All: true, Filters: make(client.Filters).Add("label", runtime.TaskIDLabel+"="+taskID),
	})
	if err != nil {
		return false, engineError(err)
	}
	found := false
	for _, item := range list.Items {
		if item.Labels[runtime.TaskIDLabel] != taskID {
			continue
		}
		if found {
			return false, fmt.Errorf("%w: multiple containers for task %s", runtime.ErrContainerAlreadyExists, taskID)
		}
		found = true
	}
	return found, nil
}

func createOptions(opts runtime.CreateOptions) (client.ContainerCreateOptions, error) {
	var result client.ContainerCreateOptions
	if strings.TrimSpace(opts.TaskID) == "" {
		return result, ErrTaskIDRequired
	}
	ref, err := reference.ParseDockerRef(opts.Image)
	if err != nil {
		return result, fmt.Errorf("%w: %w", runtime.ErrInvalidImageReference, err)
	}
	cfg := &container.Config{
		Env:          opts.Env,
		Cmd:          opts.Args,
		Labels:       map[string]string{runtime.TaskIDLabel: opts.TaskID},
		ExposedPorts: make(network.PortSet),
	}
	if opts.Command != "" {
		cfg.Entrypoint = []string{opts.Command}
	}

	nanoCPUs := math.Round(opts.CPULimit * 1e9)
	if math.IsNaN(nanoCPUs) || nanoCPUs >= math.MaxInt64 || (opts.CPULimit != 0 && nanoCPUs < 1) || opts.MemoryLimit < 0 {
		return result, ErrInvalidLimit
	}
	host := &container.HostConfig{
		Resources:     container.Resources{NanoCPUs: int64(nanoCPUs), Memory: opts.MemoryLimit},
		RestartPolicy: container.RestartPolicy{Name: container.RestartPolicyDisabled},
		PortBindings:  make(network.PortMap),
	}
	for _, p := range opts.Ports {
		proto := network.IPProtocol(strings.ToLower(p.Protocol))
		if proto == "" {
			proto = network.TCP
		}
		if p.HostPort == 0 || p.ContainerPort == 0 || (proto != network.TCP && proto != network.UDP) {
			return result, ErrInvalidPort
		}
		if p.HostIP == "" {
			p.HostIP = "127.0.0.1"
		}
		ip, err := netip.ParseAddr(p.HostIP)
		if err != nil {
			return result, fmt.Errorf("docker: invalid host IP: %w", err)
		}
		port, _ := network.PortFrom(p.ContainerPort, proto)
		cfg.ExposedPorts[port] = struct{}{}
		host.PortBindings[port] = append(host.PortBindings[port], network.PortBinding{
			HostIP: ip, HostPort: strconv.Itoa(int(p.HostPort)),
		})
	}
	for _, m := range opts.Mounts {
		// 源路径由引擎所在主机检查，客户端不创建缺失的目录。
		if !path.IsAbs(m.Source) || !path.IsAbs(m.Target) {
			return result, ErrInvalidMount
		}
		host.Mounts = append(host.Mounts, mount.Mount{
			Type: mount.TypeBind, Source: m.Source, Target: m.Target, ReadOnly: m.ReadOnly,
		})
	}
	return client.ContainerCreateOptions{
		Name: "cube-" + opts.TaskID, Image: ref.String(), Config: cfg, HostConfig: host,
	}, nil
}
