package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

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
	AddTask([]Task)
	GetTasks() []Task
	GetTaskById(id int64) *Task
	DeleteTaskById(id int64) error
}

type TaskService struct {
	tasks []Task
}

func (t *TaskService) AddTask(tasks []Task) {
	t.tasks = append(t.tasks, tasks...)
}

func (t *TaskService) GetTasks() []Task {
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
	return nil
}

func addTasksHandler(taskService ITaskService) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {
		var body []byte
		_, err := r.Body.Read(body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var tasks []Task
		if err = json.Unmarshal(body, &tasks); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		taskService.AddTask(tasks)
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte("ok"))
	}
}

func Route() {
	taskService := TaskService{tasks: nil}
	mux := http.NewServeMux()

	mux.HandleFunc("POST /tasks", addTasksHandler(&taskService))

	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		tasks := taskService.GetTasks()
		jsonTasks, err := json.Marshal(tasks)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusOK)
		w.Header().Set("X-Total-Count", strconv.Itoa(len(jsonTasks)))
		w.Header().Set("Content-type", "application/json")
		_, _ = w.Write(jsonTasks)
	})

	mux.HandleFunc("GET /tasks{id}", func(w http.ResponseWriter, r *http.Request) {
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
		jsonTasks, err := json.Marshal(*maybeTask)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-type", "application/json")
		_, _ = w.Write(jsonTasks)
	})
}
