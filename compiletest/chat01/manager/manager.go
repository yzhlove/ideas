package manager

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"maps"
	"net/http"
	"slices"
	"time"

	"github.com/golang-collections/collections/queue"
	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
	"github.com/yzhlove/ideas/compiletest/chat01/worker"
)

type Manager struct {
	Pending       queue.Queue
	TaskDB        map[uuid.UUID]*task.Task
	EventDB       map[uuid.UUID]*task.TaskEvent
	Workers       []string
	WorkerTaskMap map[string][]uuid.UUID
	TaskWorkerMap map[uuid.UUID]string
	LastWorker    int
}

func NewManager(workers []string) *Manager {
	m := &Manager{
		Pending:       *queue.New(),
		TaskDB:        make(map[uuid.UUID]*task.Task),
		EventDB:       make(map[uuid.UUID]*task.TaskEvent),
		WorkerTaskMap: make(map[string][]uuid.UUID),
		TaskWorkerMap: make(map[uuid.UUID]string),
		LastWorker:    0,
		Workers:       workers,
	}
	for _, w := range workers {
		m.WorkerTaskMap[w] = make([]uuid.UUID, 0)
	}
	return m
}

func (m *Manager) AddTask(te task.TaskEvent) {
	m.Pending.Enqueue(te)
}

func (m *Manager) GetTasks() []*task.Task {
	return slices.Collect(maps.Values(m.TaskDB))
}

func (m *Manager) SelectWorker() string {
	var newWorker int
	if m.LastWorker+1 < len(m.Workers) {
		newWorker = m.LastWorker + 1
		m.LastWorker++
	} else {
		newWorker = 0
		m.LastWorker = 0
	}
	return m.Workers[newWorker]
}

func (m *Manager) updateTask() {

	for _, w := range m.Workers {
		log.Printf("Updating tasks for %s", w)
		url := fmt.Sprintf("http://%s/tasks", w)
		resp, err := http.Get(url)
		if err != nil {
			log.Println("get ", url, err)
			continue
		}
		if resp.StatusCode != http.StatusOK {
			log.Println("get ", url, resp.StatusCode)
		}
		d := json.NewDecoder(resp.Body)
		var tasks []*task.Task
		if err = d.Decode(&tasks); err != nil {
			log.Println("decode ", url, err)
		}
		resp.Body.Close()

		for _, t := range tasks {
			_, ok := m.TaskDB[t.ID]
			if !ok {
				log.Printf("Task with ID %s not found\n", t.ID)
				return
			}

			if m.TaskDB[t.ID].State != t.State {
				m.TaskDB[t.ID].State = t.State
			}

			m.TaskDB[t.ID].StartTime = t.StartTime
			m.TaskDB[t.ID].FinishTime = t.FinishTime
			m.TaskDB[t.ID].ContainerID = t.ContainerID
		}
	}

}

func (m *Manager) SendWork() {
	if m.Pending.Len() > 0 {
		w := m.SelectWorker()
		e := m.Pending.Dequeue()
		te := e.(task.TaskEvent)
		t := te.Task
		log.Println("Pulled off pending queue: ", t)

		m.EventDB[te.ID] = &te
		m.WorkerTaskMap[w] = append(m.WorkerTaskMap[w], te.Task.ID)
		m.TaskWorkerMap[t.ID] = w

		t.State = task.Scheduled
		m.TaskDB[t.ID] = &t

		data, err := json.Marshal(te)
		if err != nil {
			log.Println(t, err)
		}

		url := fmt.Sprintf("http://%s/tasks", w)
		log.Println(url)
		resp, err := http.Post(url, "application/json", bytes.NewBuffer(data))
		if err != nil {
			log.Println(url, err)
			m.Pending.Enqueue(e)
			return
		}
		defer resp.Body.Close()

		d := json.NewDecoder(resp.Body)
		if resp.StatusCode != http.StatusCreated {
			ep := worker.ErrResponse{}
			if err = d.Decode(&ep); err != nil {
				log.Println(url, err)
				return
			}
			log.Println(resp.Status)
			return
		}

		t = task.Task{}
		err = d.Decode(&t)
		if err != nil {
			log.Println(url, err)
			return
		}
		log.Println(resp.Status, t)
	} else {
		log.Println("No worker in the queue! ")
	}
}

func (m *Manager) UpdateTasks() {
	for {
		log.Println("Updating tasks ....")
		m.updateTask()
		log.Println("Updating tasks sleep 15s....")
		time.Sleep(15 * time.Second)
	}
}

func (m *Manager) ProcessTasks() {
	for {
		log.Println("Processing tasks ....")
		m.SendWork()
		log.Println("Processing tasks sleep 10s....")
		time.Sleep(10 * time.Second)
	}
}
