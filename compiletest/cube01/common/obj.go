// Package common 定义 Manager 和 Worker 之间共享的数据结构。
package common

import (
	"time"

	"github.com/yzhlove/ideas/compiletest/cube01/task"
)

// Registration 首次注册时 NodeID 为空。重试同一次注册时复用 RequestID。
type Registration struct {
	NodeID    string    `json:"node_id,omitempty"`
	RequestID string    `json:"request_id"`
	Hostname  string    `json:"hostname"`
	OS        string    `json:"os"`
	Arch      string    `json:"arch"`
	Version   string    `json:"version"`
	StartedAt time.Time `json:"started_at"`
}

// Session 由 Manager 签发。只有 NodeID 在本机持久化。
type Session struct {
	NodeID    string `json:"node_id"`
	SessionID string `json:"session_id"`
}

// Resources 中 CPU 的单位是核，内存和磁盘的单位是字节。
type Resources struct {
	CPU    float64 `json:"cpu"`
	Memory uint64  `json:"memory"`
	Disk   uint64  `json:"disk"`
}

// Heartbeat 只报告本机就绪情况。是否离线由 Manager 判断。
type Heartbeat struct {
	Ready    bool      `json:"ready"`
	Reason   string    `json:"reason,omitempty"`
	Capacity Resources `json:"capacity"`
	Usage    Resources `json:"usage"`
}

// Assignment 是 Manager 下发的快照，Worker 只在副本上推进实际状态。
type Assignment struct {
	Task    task.Task `json:"task"`
	Version uint64    `json:"version"`
}

type Report struct {
	TaskID  string      `json:"task_id"`
	Version uint64      `json:"version"`
	Status  task.Status `json:"status"`
}
