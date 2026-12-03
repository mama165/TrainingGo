package pkg

import (
	"encoding/json"
	"errors"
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
	GetTaskById(id int64) (*Task, error)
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

func (t *TaskService) GetTaskById(id int64) (*Task, error) {
	for _, task := range t.tasks {
		if task.Id == id {
			return &task, nil
		}
	}
	return nil, nil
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

func Route() {
	taskService := TaskService{tasks: nil}
	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			var body []byte
			_, err := r.Body.Read(body)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
			}
			var tasks []Task
			if err = json.Unmarshal(body, &tasks); err != nil {

			}
			taskService.AddTask(tasks)
			w.WriteHeader(200)
			_, _ = w.Write([]byte("ok"))
		}

		if r.Method == http.MethodGet {
			idStr := r.PathValue("id")
			taskId, err := strconv.Atoi(idStr)
			if err != nil {
				w.WriteHeader(http.StatusBadRequest)
				return
			}
			task, err := taskService.GetTaskById(int64(taskId))
			if err != nil {
				var e ErrTaskNotFound
				if errors.As(err, &e) {
					w.WriteHeader(http.StatusNotFound)
					return
				}
			}

		}
	})
}
