package manager

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/yzhlove/ideas/compiletest/chat01/task"
)

type ErrResponse struct {
	HTTPStatusCode int
	Message        string
}

type Api struct {
	Address string
	Port    int
	Manager *Manager
	Router  *chi.Mux
}

func (a *Api) initRouter() {
	a.Router = chi.NewRouter()
	a.Router.Route("/tasks", func(r chi.Router) {
		r.Post("/", a.StartTaskHandler)
		r.Get("/", a.GetTaskHandler)
		r.Route("/{taskID}", func(r chi.Router) {
			r.Delete("/", a.StopTaskHandler)
		})
	})
}

func (a *Api) Start() {
	a.initRouter()
	_ = http.ListenAndServe(fmt.Sprintf("%s:%d", a.Address, a.Port), a.Router)
}

func (a *Api) GetTaskHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(a.Manager.GetTasks()); err != nil {
		log.Println("managerApi.GetTaskHandler failed ", err)
	}
}

func (a *Api) StopTaskHandler(w http.ResponseWriter, r *http.Request) {
	taskID := chi.URLParam(r, "taskID")
	if len(taskID) == 0 {
		log.Println("taskID is empty")
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tID, err := uuid.Parse(taskID)
	if err != nil {
		log.Println("managerApi.StopTaskHandler ", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	taskToStop, ok := a.Manager.TaskDB[tID]
	if !ok {
		log.Println("managerApi.StopTaskHandler ", err)
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	te := task.TaskEvent{
		ID:        uuid.New(),
		State:     task.Completed,
		Timestamp: time.Now(),
	}
	taskCopy := *taskToStop
	taskCopy.State = task.Completed
	te.Task = taskCopy
	a.Manager.AddTask(te)

	log.Println("managerApi.StopTaskHandler add task ", te.ID, taskToStop.ID)
	w.WriteHeader(http.StatusNoContent)
	return
}

func (a *Api) StartTaskHandler(w http.ResponseWriter, r *http.Request) {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()

	te := task.TaskEvent{}
	if err := d.Decode(&te); err != nil {
		log.Println("managerApi.StartTaskHandler ", err)
		e := ErrResponse{
			HTTPStatusCode: http.StatusBadRequest,
			Message:        fmt.Sprintf("error decoding json: %v", err),
		}
		_ = json.NewEncoder(w).Encode(e)
		return
	}

	a.Manager.AddTask(te)
	log.Println("managerApi.StartTaskHandler add task ", te.ID)
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(te)
	return
}
