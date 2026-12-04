package main

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
)

const TotalCountHeader = "X-Total-Count"
const ContentType = "Content-type"
const ApplicationJSON = "application/json"

type Task struct {
	Id    int64  `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

type ErrTaskNotFound struct {
	id int64
}

func (e ErrTaskNotFound) Error() string {
	return "task not found"
}

type ITaskService interface {
	AddTask(Task)
	GetTasks() []Task
	GetTaskById(id int64) *Task
	DeleteTaskById(id int64) error
}

type TaskService struct {
	tasks []Task
}

func (t *TaskService) AddTask(task Task) {
	t.tasks = append(t.tasks, task)
}

func (t *TaskService) GetTasks() []Task {
	if t.tasks == nil {
		return []Task{}
	}
	return t.tasks
}

func (t *TaskService) GetTaskById(id int64) *Task {
	for _, task := range t.tasks {
		if task.Id == id {
			return &task
		}
	}
	return nil
}

func addTasksHandler(taskService ITaskService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var task Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(task.Title) == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusCreated)
		taskService.AddTask(task)
	}
}

func getTasksHandler(taskService ITaskService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		tasks := taskService.GetTasks()

		w.Header().Set(TotalCountHeader, strconv.Itoa(len(tasks)))
		w.Header().Set(ContentType, ApplicationJSON)

		if err := json.NewEncoder(w).Encode(tasks); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func getTaskById(taskService ITaskService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		taskId, err := strconv.Atoi(idStr)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		maybeTask := taskService.GetTaskById(int64(taskId))
		if maybeTask == nil {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set(ContentType, ApplicationJSON)
		if err = json.NewEncoder(w).Encode(maybeTask); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
	}
}

func (t *TaskService) DeleteTaskById(id int64) error {
	ta := make([]Task, 0)
	var found bool
	for _, task := range t.tasks {
		if task.Id == id {
			found = true
			continue
		}
		ta = append(ta, task)
	}
	if !found {
		return ErrTaskNotFound{id}
	}
	t.tasks = ta
	return nil
}

func buildMux(taskService ITaskService) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", addTasksHandler(taskService))

	mux.HandleFunc("GET /tasks", getTasksHandler(taskService))

	mux.HandleFunc("GET /tasks/{id}", getTaskById(taskService))
	return mux
}
