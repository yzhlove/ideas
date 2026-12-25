package docker

import (
	"context"
	"fmt"
	"log"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

func (d *DockerRuntime) ImageReady(ctx context.Context, image string) (bool, error) {
	ctx, cancel := context.WithTimeout(ctx, d.config.ImageReadyTimeout)
	defer cancel()
	_, err := d.client.ImageInspect(ctx, image)
	if errdefs.IsNotFound(err) {
		return false, nil
	}
	return err == nil, engineError(err)
}

func (d *DockerRuntime) ImagePull(ctx context.Context, image string) error {
	ctx, cancel := context.WithTimeout(ctx, d.config.PullTimeout)
	defer cancel()
	stream, err := d.client.ImagePull(ctx, image, client.ImagePullOptions{})
	if err != nil {
		if errdefs.IsNotFound(err) {
			return fmt.Errorf("%w: %w", runtime.ErrImageNotFound, err)
		}
		return fmt.Errorf("%w: %w", runtime.ErrImagePullFailed, engineError(err))
	}

	// JSONMessages 负责关闭流。只有消费完整个响应后才能确认拉取成功。
	var lastProgress time.Time
	for msg, err := range stream.JSONMessages(ctx) {
		if err != nil {
			return fmt.Errorf("%w: %w", runtime.ErrImagePullFailed, err)
		}
		if msg.Error != nil {
			return fmt.Errorf("%w: %w", runtime.ErrImagePullFailed, msg.Error)
		}
		if p := msg.Progress; p != nil && p.Total > 0 {
			if p.Current < p.Total && time.Since(lastProgress) < time.Second {
				continue
			}
			log.Printf("pull %s %s %s %d/%d", image, msg.ID, msg.Status, p.Current, p.Total)
			lastProgress = time.Now()
		} else if msg.Status != "" {
			log.Printf("pull %s %s %s", image, msg.ID, msg.Status)
		}
	}
	return ctx.Err()
}
