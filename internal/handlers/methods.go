package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"tasks-api/internal/methods"
	"tasks-api/internal/models"
	"tasks-api/internal/storage"
)

func NewHandler(storage storage.MemStorage) Handlers {

	return &Handler{Store: storage}

}

func (h *Handler) TasksCollection(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	response, _ := io.ReadAll(r.Body)

	switch method {
	case methods.GET:
	case methods.POST:

		var answer models.Task

		countTasks := len(h.Store.List()) + 1

		err := json.Unmarshal(response, &answer)

		if err != nil {
			fmt.Println(err.Error())
			return
		}

		task := models.NewTask(countTasks, answer)

		h.Store.Create(task)

		fmt.Println(h.Store.List())
		fmt.Println(len(h.Store.List()))

	default:

		type answer struct {
			Status  int
			Message string
		}

		var response answer

		response.Status = 405
		response.Message = "Данный метод не поддерживается!"

		resp, _ := json.Marshal(response)

		fmt.Println(string(resp))

		rw.Write(resp)

	}

}

func (h *Handler) TaskItem(rw http.ResponseWriter, r *http.Request) {

	// method := r.Method

	rw.Write([]byte("Hello2"))

}
