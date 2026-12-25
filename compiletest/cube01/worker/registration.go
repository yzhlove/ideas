package worker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/yzhlove/ideas/compiletest/cube01/common"
)

// registrationInfo 只在 Run 启动时读取一次，重连时保留原来的启动时间。
func (w *Worker) registrationInfo() (common.Registration, error) {
	host, err := os.Hostname()
	if err != nil {
		return common.Registration{}, fmt.Errorf("worker: hostname: %w", err)
	}
	id, err := loadNodeID(w.nodeIDPath())
	if err != nil {
		return common.Registration{}, err
	}
	return common.Registration{
		NodeID:    id,
		Hostname:  host,
		OS:        runtime.GOOS,
		Arch:      runtime.GOARCH,
		Version:   w.config.Version,
		StartedAt: time.Now().UTC(),
	}, nil
}

// register 为新会话生成一次 RequestID，注册请求失败时复用它。
func (w *Worker) register(ctx context.Context, reg common.Registration) (common.Session, error) {
	reg.RequestID = uuid.NewString()
	for ctx.Err() == nil {
		req, cancel := context.WithTimeout(ctx, w.config.RequestTimeout)
		session, err := w.manager.Register(req, reg)
		cancel()
		if err != nil {
			w.waitForRetry(ctx, reg.NodeID, err)
			continue
		}
		if err := w.acceptSession(reg.NodeID, session); err != nil {
			return common.Session{}, err
		}
		return session, nil
	}
	return common.Session{}, ctx.Err()
}

// acceptSession 首次注册时保存节点身份，后续注册只校验，不覆盖已有 ID。
func (w *Worker) acceptSession(nodeID string, session common.Session) error {
	id := session.NodeID
	if id == "" || id != strings.TrimSpace(id) || strings.TrimSpace(session.SessionID) == "" {
		return errors.New("worker: incomplete registration response")
	}
	if nodeID != "" && nodeID != id {
		return fmt.Errorf("worker: manager changed node ID from %q to %q", nodeID, id)
	}
	if nodeID == "" {
		if err := saveNodeID(w.nodeIDPath(), id); err != nil {
			return fmt.Errorf("worker: save node ID: %w", err)
		}
	}
	return nil
}

func (w *Worker) nodeIDPath() string {
	return filepath.Join(w.config.DataDir, "node-id")
}

func loadNodeID(path string) (string, error) {
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("worker: read node ID: %w", err)
	}
	id := strings.TrimSpace(string(data))
	if id == "" {
		return "", errors.New("worker: empty node ID file")
	}
	return id, nil
}

func saveNodeID(path, id string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".node-id-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	_, err = f.WriteString(id)
	if err := errors.Join(err, f.Close()); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
