package worker

import (
	"sync"
	"sync/atomic"
	"time"

	"github.com/yzhlove/ideas/compiletest/cube01/runtime"
)

type Config struct {
	DataDir           string
	Version           string
	HeartbeatInterval time.Duration
	SyncInterval      time.Duration
	RequestTimeout    time.Duration
}

type Worker struct {
	config  Config
	manager Manager
	runtime runtime.Runtime
	running atomic.Bool
	// 仅缓存已执行、尚未收到 Manager 确认的停止操作，TaskID → ContainerID。
	stopped sync.Map
}
