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

type answerReq struct {
	Status  int
	Message string
	Data    any
}

func NewHandler(storage storage.MemStorage) Handlers {

	return &Handler{Store: storage}

}

func (h *Handler) TasksCollection(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	response, _ := io.ReadAll(r.Body)

	switch method {
	case methods.GET:

		var response answerReq

		response.Status = 200
		response.Message = "Данные получены успешно!"
		response.Data = h.Store.List()

		resp, _ := json.Marshal(response)

		rw.Write(resp)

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

		var response answerReq

		response.Status = 200
		response.Message = "Задача создана успешно!"

		resp, _ := json.Marshal(response)

		rw.Write(resp)

	default:

		var response answerReq

		response.Status = 405
		response.Message = "Данный метод не поддерживается!"

		resp, _ := json.Marshal(response)

		rw.Write(resp)

	}

}

func (h *Handler) TaskItem(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	body, _ := io.ReadAll(r.Body)

	var answer int
	json.Unmarshal(body, &answer)

	switch method {
	case methods.GET:

		id := answer

		for _, task := range h.Store.List() {

			if task.ID == id {
				var response answerReq
				response.Message = "Ok"
				response.Status = 200
				response.Data = task
				resp, _ := json.Marshal(response)
				rw.Write(resp)
				break
			}

		}

	case methods.DELETE:
	case methods.PUT:
	default:

		var response answerReq

		response.Status = 405
		response.Message = "Данный метод не поддерживается!"

		resp, _ := json.Marshal(response)

		rw.Write(resp)

	}

}
