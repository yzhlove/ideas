package docker

import (
	"context"
	"io"
	"time"

	"github.com/moby/moby/client"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

// Config 中的超时为零时使用默认值。Follow 日志的生命周期由调用方控制。
type Config struct {
	runtime.ImageManagerConfig
	ListTimeout        time.Duration
	ImageReadyTimeout  time.Duration
	CreateTimeout      time.Duration
	StartTimeout       time.Duration
	StopTimeout        time.Duration // 等待进程优雅退出的时间
	StopRequestTimeout time.Duration // 包括优雅退出及引擎清理时间
	RemoveTimeout      time.Duration
	LogTimeout         time.Duration
}

type DockerRuntime struct {
	config Config
	client *client.Client
	images *runtime.ImageManager
}

type stopResponseKey struct{}

type logStream struct {
	*io.PipeReader
	cancel context.CancelFunc
}
