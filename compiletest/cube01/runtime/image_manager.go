package runtime

import (
	"context"
	"errors"
	"fmt"
	"time"

	// 注册镜像摘要校验所需的 SHA-256、SHA-384 和 SHA-512。
	_ "crypto/sha256"
	_ "crypto/sha512"

	"github.com/distribution/reference"
	"golang.org/x/sync/semaphore"
)

// NewImageManager 为同一存储、命名空间和平台创建共享的镜像管理器。
func NewImageManager(config ImageManagerConfig, service ImageService) (*ImageManager, error) {
	if service == nil {
		return nil, ErrImageServiceRequired
	}
	switch config.PullPolicy {
	case "":
		config.PullPolicy = PullIfNotPresent
	case PullIfNotPresent, PullAlways, PullNever:
	default:
		return nil, ErrInvalidPullPolicy
	}
	if config.PullTimeout < 0 {
		return nil, ErrInvalidPullTimeout
	}
	if config.PullTimeout == 0 {
		config.PullTimeout = 5 * time.Minute
	}
	if config.MaxConcurrentPulls < 0 {
		return nil, ErrInvalidPullConcurrency
	}

	m := &ImageManager{config: config, service: service}
	if config.MaxConcurrentPulls > 0 {
		m.pullSlots = semaphore.NewWeighted(int64(config.MaxConcurrentPulls))
	}
	return m, nil
}

// EnsureImage 在创建容器前按需准备镜像。只合并进行中的请求，不缓存结果。
// 调用方取消时独立退出等待，共享操作继续到完成或 PullTimeout 到期。
func (m *ImageManager) EnsureImage(ctx context.Context, image string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	ref, err := reference.ParseDockerRef(image)
	if err != nil {
		return fmt.Errorf("%w %q: %w", ErrInvalidImageReference, image, err)
	}

	name := ref.String()
	result := m.inFlight.DoChan(name, func() (any, error) {
		// 第一个 Task 的取消和截止时间不能影响其他等待同一镜像的 Task。
		shared, cancel := context.WithTimeout(context.WithoutCancel(ctx), m.config.PullTimeout)
		defer cancel()
		return nil, m.prepareImage(shared, name)
	})
	select {
	case <-ctx.Done():
		return ctx.Err()
	case r := <-result:
		return r.Err
	}
}

func (m *ImageManager) prepareImage(ctx context.Context, image string) error {
	if m.config.PullPolicy != PullAlways {
		ready, err := m.service.ImageReady(ctx, image)
		if err != nil {
			return fmt.Errorf("check image %q: %w", image, err)
		}
		if ready {
			return nil
		}
		if m.config.PullPolicy == PullNever {
			return fmt.Errorf("%w: %s", ErrImageNotFound, image)
		}
	}

	// 只有实际拉取才占用名额，本地已有的镜像无需排队。
	if m.pullSlots != nil {
		if err := m.pullSlots.Acquire(ctx, 1); err != nil {
			return err
		}
		defer m.pullSlots.Release(1)
	}
	if err := m.service.ImagePull(ctx, image); err != nil {
		if errors.Is(err, ErrImagePullFailed) {
			return fmt.Errorf("pull image %q: %w", image, err)
		}
		return fmt.Errorf("%w for %q: %w", ErrImagePullFailed, image, err)
	}
	return nil
}
