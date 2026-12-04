package main

import (
	"sort"
	"sync"
)

func main() {

}

type Task struct {
	id int64
}

type ITaskStore interface {
	Add(task Task)
	Get(id int64) (Task, bool)
	Delete(id int64) bool
	List() []Task
}

type TaskStore struct {
	mu    sync.RWMutex
	tasks map[int64]Task
}

func NewTaskStore() *TaskStore {
	return &TaskStore{tasks: make(map[int64]Task)}
}

func (t *TaskStore) Add(task Task) {
	t.tasks[task.id] = task
}

func (t *TaskStore) Get(id int64) (Task, bool) {
	task, exists := t.tasks[id]
	return task, exists
}

func (t *TaskStore) Delete(id int64) bool {
	if _, ok := t.Get(id); !ok {
		return false
	}
	delete(t.tasks, id)
	return true
}

func (t *TaskStore) List() []Task {
	tasks := make([]Task, 0)
	for _, task := range t.tasks {
		tasks = append(tasks, task)
	}
	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].id > tasks[j].id
	})
	return tasks
}
