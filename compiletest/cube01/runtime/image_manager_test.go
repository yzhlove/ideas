package runtime

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"
)

type imageServiceStub struct {
	ready func(context.Context, string) (bool, error)
	pull  func(context.Context, string) error
}

func (s imageServiceStub) ImageReady(ctx context.Context, image string) (bool, error) {
	return s.ready(ctx, image)
}

func (s imageServiceStub) ImagePull(ctx context.Context, image string) error {
	return s.pull(ctx, image)
}

func testImageManager(t *testing.T, config ImageManagerConfig, service ImageService) *ImageManager {
	t.Helper()
	m, err := NewImageManager(config, service)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestImagePullPolicy(t *testing.T) {
	for _, tc := range []struct {
		name   string
		policy PullPolicy
		ready  bool
		checks int
		pulls  int
		want   error
	}{
		{"default hit", "", true, 1, 0, nil},
		{"missing", PullIfNotPresent, false, 1, 1, nil},
		{"always", PullAlways, true, 0, 1, nil},
		{"never hit", PullNever, true, 1, 0, nil},
		{"never miss", PullNever, false, 1, 0, ErrImageNotFound},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var checks, pulls int
			service := imageServiceStub{
				ready: func(context.Context, string) (bool, error) {
					checks++
					return tc.ready, nil
				},
				pull: func(context.Context, string) error {
					pulls++
					return nil
				},
			}
			m := testImageManager(t, ImageManagerConfig{PullPolicy: tc.policy}, service)
			err := m.EnsureImage(t.Context(), "redis:6")
			if !errors.Is(err, tc.want) || checks != tc.checks || pulls != tc.pulls {
				t.Fatalf("checks=%d pulls=%d err=%v", checks, pulls, err)
			}
		})
	}
}

func TestEnsureImageChecksLocalStateAgain(t *testing.T) {
	var ready bool
	var checkErr error
	var pulls int
	service := imageServiceStub{
		ready: func(context.Context, string) (bool, error) { return ready, checkErr },
		pull: func(context.Context, string) error {
			pulls++
			ready = true
			return nil
		},
	}
	m := testImageManager(t, ImageManagerConfig{}, service)
	for range 2 {
		if err := m.EnsureImage(t.Context(), "redis"); err != nil {
			t.Fatal(err)
		}
	}
	if pulls != 1 {
		t.Fatalf("expected a single pull before eviction, got %d", pulls)
	}
	ready = false
	checkErr = ErrRuntimeUnavailable
	if err := m.EnsureImage(t.Context(), "redis"); !errors.Is(err, checkErr) || pulls != 1 {
		t.Fatalf("failed local check: err=%v pulls=%d", err, pulls)
	}
	checkErr = nil
	if err := m.EnsureImage(t.Context(), "redis"); err != nil || pulls != 2 {
		t.Fatalf("after eviction: err=%v pulls=%d", err, pulls)
	}
}

func TestEnsureImageRejectsInvalidInput(t *testing.T) {
	service := imageServiceStub{}
	if _, err := NewImageManager(ImageManagerConfig{}, nil); !errors.Is(err, ErrImageServiceRequired) {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		cfg  ImageManagerConfig
		want error
	}{
		{ImageManagerConfig{PullPolicy: "invalid"}, ErrInvalidPullPolicy},
		{ImageManagerConfig{PullTimeout: -1}, ErrInvalidPullTimeout},
		{ImageManagerConfig{MaxConcurrentPulls: -1}, ErrInvalidPullConcurrency},
	} {
		if _, err := NewImageManager(tc.cfg, service); !errors.Is(err, tc.want) {
			t.Fatalf("config %+v: got %v, want %v", tc.cfg, err, tc.want)
		}
	}
	m := testImageManager(t, ImageManagerConfig{}, service)
	if err := m.EnsureImage(t.Context(), "bad image"); !errors.Is(err, ErrInvalidImageReference) {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := m.EnsureImage(ctx, "redis"); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestEnsureImageSharedPull(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var checks, pulls atomic.Int32
		release := make(chan struct{})
		service := imageServiceStub{
			ready: func(context.Context, string) (bool, error) {
				checks.Add(1)
				return false, nil
			},
			pull: func(ctx context.Context, image string) error {
				if image != "docker.io/library/redis:latest" {
					t.Errorf("unexpected image %q", image)
				}
				pulls.Add(1)
				select {
				case <-release:
					return nil
				case <-ctx.Done():
					return ctx.Err()
				}
			},
		}
		m := testImageManager(t, ImageManagerConfig{}, service)
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		first := make(chan error, 1)
		go func() { first <- m.EnsureImage(ctx, "redis") }()
		synctest.Wait()

		waiter := make(chan error, 1)
		go func() { waiter <- m.EnsureImage(t.Context(), "docker.io/library/redis:latest") }()
		synctest.Wait()
		cancel()
		if err := <-first; !errors.Is(err, context.Canceled) {
			t.Errorf("first task: %v", err)
		}
		close(release)
		if err := <-waiter; err != nil {
			t.Fatal(err)
		}
		if checks.Load() != 1 || pulls.Load() != 1 {
			t.Fatalf("checks=%d pulls=%d", checks.Load(), pulls.Load())
		}
	})
}

func TestEnsureImagePullLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		release := make(chan struct{})
		var started atomic.Int32
		service := imageServiceStub{
			ready: func(_ context.Context, image string) (bool, error) {
				return image == "docker.io/library/alpine:latest", nil
			},
			pull: func(context.Context, string) error {
				started.Add(1)
				<-release
				return nil
			},
		}
		m := testImageManager(t, ImageManagerConfig{MaxConcurrentPulls: 2}, service)
		results := make(chan error, 3)
		for _, name := range []string{"redis:6", "redis:7", "redis@sha256:" + strings.Repeat("a", 64)} {
			go func() { results <- m.EnsureImage(t.Context(), name) }()
		}
		synctest.Wait()
		if got := started.Load(); got != 2 {
			t.Errorf("started %d pulls, want 2", got)
		}
		// 已就绪的本地镜像不需要等其他下载释放名额。
		if err := m.EnsureImage(t.Context(), "alpine"); err != nil {
			t.Error(err)
		}
		close(release)
		for range 3 {
			if err := <-results; err != nil {
				t.Fatal(err)
			}
		}
		if started.Load() != 3 {
			t.Fatal("different tags and digests must not share a pull")
		}
	})
}

func TestEnsureImageRetryAfterTimeout(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var attempts int
		service := imageServiceStub{pull: func(ctx context.Context, _ string) error {
			attempts++
			if attempts == 1 {
				<-ctx.Done()
				return ctx.Err()
			}
			return nil
		}}
		cfg := ImageManagerConfig{PullPolicy: PullAlways, PullTimeout: time.Second, MaxConcurrentPulls: 1}
		m := testImageManager(t, cfg, service)
		err := m.EnsureImage(t.Context(), "redis")
		if !errors.Is(err, context.DeadlineExceeded) || !errors.Is(err, ErrImagePullFailed) {
			t.Fatalf("pull failure should preserve its cause: %v", err)
		}
		if err := m.EnsureImage(t.Context(), "redis"); err != nil {
			t.Fatal(err)
		}
	})
}
