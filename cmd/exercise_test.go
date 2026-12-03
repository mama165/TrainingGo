package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_Add_Tasks(t *testing.T) {
	taskService := TaskService{tasks: nil}
	ass := require.New(t)

	body := strings.NewReader("{id:65441,title:'baaaaa',done:true}")
	r := httptest.NewRequest(http.MethodPost, "/tasks", body)
	w := httptest.NewRecorder()
	addTasksHandler(&taskService)(w, r)
	response := w.Result()
	defer response.Body.Close()

	ass.Equal(http.StatusCreated, response.StatusCode)
}
