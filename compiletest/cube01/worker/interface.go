package worker

import (
	"context"

	"github.com/yzhlove/ideas/compiletest/cube01/common"
)

// Manager 的实现需支持并发调用，校验会话和任务版本。
type Manager interface {
	Register(context.Context, common.Registration) (common.Session, error)
	Heartbeat(context.Context, common.Session, common.Heartbeat) error
	// 返回本节点的非终态任务，以及本机容器关联的已知终态任务。
	Assignments(ctx context.Context, session common.Session, localTaskIDs []string) ([]common.Assignment, error)
	// 只有结果已持久化或相同结果已经提交，才返回 nil。
	Report(context.Context, common.Session, common.Report) error
}
