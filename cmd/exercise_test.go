package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Add_Tasks(t *testing.T) {
	taskService := TaskService{tasks: nil}
	ass := require.New(t)
	tasks := taskService.GetTasks()
	ass.Len(tasks, 0)

	body := strings.NewReader(`{"id":15244,"title":"welcome","done":true}`)
	r := httptest.NewRequest(http.MethodPost, "/tasks", body)
	w := httptest.NewRecorder()
	addTasksHandler(&taskService)(w, r)
	response := w.Result()
	defer response.Body.Close()

	ass.Equal(http.StatusCreated, response.StatusCode)
	tasks = taskService.GetTasks()
	ass.Len(tasks, 1)
}

func TestTaskService_GetTasks(t *testing.T) {
	ass := require.New(t)
	taskService := TaskService{tasks: []Task{
		{
			Id:    864352131,
			Title: "whatever",
			Done:  true,
		},
		{
			Id:    752111,
			Title: "hello",
			Done:  false,
		},
	}}
	mux := buildMux(&taskService)
	r := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	response := w.Result()
	defer response.Body.Close()

	ass.NotEmpty(w.Body)

	var tasks []Task
	err := json.Unmarshal(w.Body.Bytes(), &tasks)
	ass.NoError(err)
	ass.Len(tasks, 2)

	ass.Equal(http.StatusOK, response.StatusCode)
	ass.Equal("2", w.Header().Get(TotalCountHeader))
	ass.Equal(ApplicationJSON, w.Header().Get(ContentType))
}

func TestTaskService_GetTask_By_ID_No_Task(t *testing.T) {
	ass := require.New(t)
	taskService := TaskService{tasks: nil}
	mux := buildMux(&taskService)

	r := httptest.NewRequest(http.MethodGet, "/tasks/1213", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	response := w.Result()
	defer response.Body.Close()

	ass.Empty(w.Body)
	ass.Equal(http.StatusNotFound, response.StatusCode)
}
