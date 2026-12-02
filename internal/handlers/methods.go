package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"tasks-api/internal/data"
	"tasks-api/internal/intlogger"
	"tasks-api/internal/methods"
	"tasks-api/internal/models"
	"tasks-api/internal/storage"
)

func NewHandler(storage storage.MemStorage, logger intlogger.Logger) Handlers {

	return &Handler{Store: storage, Logger: logger}

}

func (h *Handler) TasksCollection(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	body, _ := io.ReadAll(r.Body)

	log := fmt.Sprintf("IP: %s\n\t\t\t\t\t\t\tMethod: %s\n\t\t\t\t\t\t\tPath: %s\n\r", r.RemoteAddr, method, r.Pattern)
	h.Logger.WriteLog(log)

	switch method {
	case methods.GET:

		resp := data.NewResponseWithData(200, "Данные получены успешно!", h.Store.List())
		rw.Write(resp)

	case methods.POST:

		var answer models.Task

		countTasks := len(h.Store.List()) + 1

		err := json.Unmarshal(body, &answer)

		if err != nil {
			resp := data.NewResponseStatus(500, "Internal Server Error")
			rw.Write(resp)
			return
		}

		task := models.NewTask(countTasks, answer)
		_, err = h.Store.Create(task)

		if err != nil {
			resp := data.NewResponseStatus(500, "Internal Server Error")
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(201, "Задача успешно создана!", task)

		rw.Write(resp)

	default:
		resp := data.NewResponseStatus(405, "Данный метод не поддерживается!")
		rw.Write(resp)
	}

}

func (h *Handler) TaskItem(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	id, _ := strconv.Atoi(r.URL.Query().Get("id"))

	log := fmt.Sprintf("IP: %s\n\t\t\t\t\t\t\tMethod: %s\n\t\t\t\t\t\t\tPath: %s\n\r", r.RemoteAddr, method, r.Pattern)
	h.Logger.WriteLog(log)

	switch method {
	case methods.GET:

		task, ok := h.Store.Get(id)

		if !ok {
			resp := data.NewResponseWithData(404, "Failed!", "Null")
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(200, "Ok!", task)
		rw.Write(resp)

	case methods.DELETE:

		var status int

		err := h.Store.Delete(id)

		if err != nil {

			if err.Error() == "Internal Server Error" {
				status = 500
			} else {
				status = 404
			}

			resp := data.NewResponseStatus(status, err.Error())
			rw.Write(resp)

			return

		}

		resp := data.NewResponseStatus(200, "Удаление задачи прошло успешно!")
		rw.Write(resp)

	case methods.PUT:

		var newTask models.Task

		body, err := io.ReadAll(r.Body)

		json.Unmarshal(body, &newTask)

		if err != nil {
			resp := data.NewResponseStatus(500, "Internal Server Error")
			rw.Write(resp)
			return
		}

		task, err := h.Store.Update(id, &newTask)

		if err != nil {
			resp := data.NewResponseStatus(404, err.Error())
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(200, "Ok", task)
		rw.Write(resp)

	default:
		resp := data.NewResponseStatus(405, "Данный метод не поддерживается!")
		rw.Write(resp)
	}

}
