package main

import (
	"encoding/json"
	"io"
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
	taskService := TaskService{tasks: []Task{
		{
			Id:    864352131,
			Title: "whatever",
			Done:  true,
		},
	}}
	ass := require.New(t)

	r := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	w := httptest.NewRecorder()
	getTasksHandler(&taskService)(w, r)
	response := w.Result()
	defer response.Body.Close()

	jsonTasks, err := io.ReadAll(response.Body)
	ass.NoError(err)

	var tasks []Task
	err = json.Unmarshal(jsonTasks, &tasks)
	ass.NoError(err)
	ass.Len(tasks, 1)

	ass.Equal(http.StatusOK, response.StatusCode)
	ass.Equal("1", w.Header().Get(TotalCountHeader))
	ass.Equal(ApplicationJSON, w.Header().Get(ContentType))
}

func TestTaskService_GetTask_By_ID_No_Task(t *testing.T) {
	taskService := TaskService{tasks: nil}
	ass := require.New(t)

	r := httptest.NewRequest(http.MethodGet, "/tasks/1213", nil)
	w := httptest.NewRecorder()
	getTaskById(&taskService)(w, r)
	response := w.Result()
	defer response.Body.Close()

	jsonTasks, err := io.ReadAll(response.Body)
	ass.NoError(err)

	var tasks []Task
	println("json is : ", string(jsonTasks))
	err = json.Unmarshal(jsonTasks, &tasks)
	ass.NoError(err)
	ass.Len(tasks, 0)

	ass.Equal(http.NotFound, response.StatusCode)
	ass.Equal(ApplicationJSON, w.Header().Get(ContentType))
}
