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

func Test_Add_Tasks_Invalid_JSON(t *testing.T) {
	taskService := TaskService{tasks: nil}
	ass := require.New(t)
	tasks := taskService.GetTasks()
	ass.Len(tasks, 0)

	table := []struct{ invalidJson string }{
		{
			`{"id"::::::15244,"title":"welcome","done":true}`,
		},
		{
			`{"id":163532,"title":"   ","done":true}`,
		},
		{
			`{"id":163532,"title":"","done":true}`,
		},
	}

	for _, input := range table {
		body := strings.NewReader(input.invalidJson)
		r := httptest.NewRequest(http.MethodPost, "/tasks", body)
		w := httptest.NewRecorder()
		addTasksHandler(&taskService)(w, r)
		response := w.Result()
		defer response.Body.Close()

		ass.Equal(http.StatusBadRequest, response.StatusCode)
		tasks = taskService.GetTasks()
		ass.Len(tasks, 0)
	}
}

func TestTaskService_GetTasks_EmptyResult(t *testing.T) {
	ass := require.New(t)
	taskService := TaskService{tasks: nil}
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
	ass.Empty(tasks)

	ass.Equal("[]\n", w.Body.String())

	ass.Equal(http.StatusOK, response.StatusCode)
	ass.Equal("0", response.Header.Get(TotalCountHeader))
	ass.Equal(ApplicationJSON, response.Header.Get(ContentType))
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
	ass.Equal("2", response.Header.Get(TotalCountHeader))
	ass.Equal(ApplicationJSON, response.Header.Get(ContentType))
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

func TestTaskService_GetTask_By_ID(t *testing.T) {
	ass := require.New(t)
	task := Task{Id: 1213, Title: "hello", Done: false}
	taskService := TaskService{tasks: []Task{task}}
	mux := buildMux(&taskService)
	r := httptest.NewRequest(http.MethodGet, "/tasks/1213", nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)

	response := w.Result()
	defer response.Body.Close()

	var foundTask Task
	err := json.Unmarshal(w.Body.Bytes(), &foundTask)
	ass.NoError(err)
	ass.Equal(task, foundTask)

	ass.Equal(http.StatusOK, response.StatusCode)
	ass.Equal(ApplicationJSON, response.Header.Get(ContentType))
}
