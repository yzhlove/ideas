package manager

import (
	"fmt"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
)

type Manager struct {
	Pending       queue.Queue
	TaskDB        map[string]*task.Task
	EventDB       map[string][]*task.Task
	Workers       []string
	WorkerTaskMap map[string][]uuid.UUID
	TaskWorkerMap map[uuid.UUID]string
}

func (m *Manager) SelectWorker() {
	fmt.Println("SelectWorker start")
}

func (m *Manager) UpdateTasks() {
	fmt.Println("UpdateTasks start")
}

func (m *Manager) SendWorker() {
	fmt.Println("SendWorker start")
}
