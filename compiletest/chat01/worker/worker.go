package worker

import (
	"errors"
	"fmt"
	"log"
	"maps"
	"slices"
	"time"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
)

// Worker 接受来自 manager的任务，运行任务
type Worker struct {
	Name      string
	Queue     queue.Queue
	DB        map[uuid.UUID]*task.Task
	TaskCount int
	*Stats
}

func NewWorker(name string) *Worker {
	return &Worker{
		Name:  name,
		Queue: *queue.New(),
		DB:    make(map[uuid.UUID]*task.Task),
	}
}

func (w *Worker) AddTask(t task.Task) {
	w.Queue.Enqueue(t)
}

func (w *Worker) GetTasks() []*task.Task {
	return slices.Collect(maps.Values(w.DB))
}

func (w *Worker) runTask() task.DockerResult {
	t := w.Queue.Dequeue()
	if t == nil {
		log.Println("No task to run")
		return task.DockerResult{Error: nil}
	}

	// 队列中的最新任务
	taskQueued := t.(task.Task)
	// 持久化任务对象
	taskPersisted := w.DB[taskQueued.ID]
	// 如果任务对象没有被持久化，则说明是首次处理
	if taskPersisted == nil {
		taskPersisted = &taskQueued
		w.DB[taskQueued.ID] = taskPersisted
	}

	var result task.DockerResult
	if task.ValidStateTransition(taskPersisted.State, taskQueued.State) {
		switch taskQueued.State {
		case task.Scheduled:
			result = w.StartTask(taskQueued)
		case task.Completed:
			result = w.StopTask(taskQueued)
		default:
			result.Error = errors.New("Invalid task state")
		}
	} else {
		err := fmt.Errorf("")
		result.Error = err
	}
	return result
}

func (w *Worker) StartTask(t task.Task) task.DockerResult {
	t.StartTime = time.Now().UTC()
	cc := task.NewConfig(&t)
	d := task.NewDocker(cc)
	res := d.Run()
	if res.Error != nil {
		log.Println("worker.StartTask: ", res.Error)
		t.State = task.Failed
		w.DB[t.ID] = &t
		return res
	}

	t.ContainerID = res.ContainerID
	t.State = task.Running
	w.DB[t.ID] = &t
	log.Println("worker.StartTask: ", t.ContainerID, t.ID)
	return res
}

func (w *Worker) StopTask(t task.Task) task.DockerResult {
	cc := task.NewConfig(&t)
	d := task.NewDocker(cc)

	res := d.Stop(t.ContainerID)
	if res.Error != nil {
		log.Println("worker.StopTask error => ", res.Error)
	}
	t.FinishTime = time.Now().UTC()
	t.State = task.Completed
	w.DB[t.ID] = &t
	log.Println("worker.StopTask stopping... ", t.ContainerID, t.ID)
	return res
}

func (w *Worker) CollectStats() {
	var err error
	for {
		log.Println("worker.CollectStats")
		if w.Stats, err = GetStats(); err != nil {
			log.Println("worker.CollectStats error => ", err)
			panic(err)
		}
		w.Stats.TaskCount = w.TaskCount
		log.Println("time sleep...")
		time.Sleep(15 * time.Second)
	}
}

func (w *Worker) RunTasks() {
	for {
		if w.Queue.Len() > 0 {
			res := w.runTask()
			if res.Error != nil {
				log.Println("worker.RunTasks error => ", res.Error)
			}
		} else {
			log.Println("worker.RunTasks queue is empty")
		}
		log.Println("worker.RunTasks sleep 10s")
		time.Sleep(10 * time.Second)
	}
}
