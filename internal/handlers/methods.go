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
	"tasks-api/statustemplate"
)

func NewHandler(storage storage.MemStorage, logger intlogger.Logger) Handlers {

	return &Handler{Store: storage, Logger: logger}

}

func (h *Handler) TasksCollection(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	log := fmt.Sprintf("IP: %s\n\t\t\t\t\t\t\tMethod: %s\n\t\t\t\t\t\t\tPath: %s\n\r", r.RemoteAddr, method, r.URL.Path)

	err := h.Logger.WriteLog(log)

	if err != nil {
		fmt.Printf("Error: %s\n", err)
	}

	switch method {
	case methods.GET:

		resp := data.NewResponseWithData(rw, statustemplate.OK200(), h.Store.List())
		rw.WriteHeader(200)
		rw.Write(resp)

	case methods.POST:

		var answer models.Task

		body, err := io.ReadAll(r.Body)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.InternalServerError500())
			rw.WriteHeader(500)
			rw.Write(resp)
			return
		}

		NewID := h.Store.GetLastID() + 1

		err = json.Unmarshal(body, &answer)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.InternalServerError500())
			rw.WriteHeader(500)
			rw.Write(resp)
			return
		}

		if !data.InputDataIsValid(&answer) {
			resp := data.NewResponseStatus(rw, statustemplate.BadRequest400())
			rw.WriteHeader(400)
			rw.Write(resp)
			return
		}

		task := models.NewTask(NewID, answer)

		for {
			if !h.Store.StorageIsBlocked() {
				break
			}
		}

		_, err = h.Store.Create(task)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.InternalServerError500())
			rw.WriteHeader(500)
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(rw, statustemplate.Created201(), task)
		rw.WriteHeader(201)
		rw.Write(resp)

	default:
		resp := data.NewResponseStatus(rw, statustemplate.MethodNotAllowed405())
		rw.WriteHeader(405)
		rw.Write(resp)
	}

}

func (h *Handler) TaskItem(rw http.ResponseWriter, r *http.Request) {

	method := r.Method

	id, err := strconv.Atoi(r.PathValue("id"))

	if err != nil {
		http.Error(rw, "invalid task id", http.StatusBadRequest)
		return
	}

	log := fmt.Sprintf("IP: %s\n\t\t\t\t\t\t\tMethod: %s\n\t\t\t\t\t\t\tPath: %s\n\r", r.RemoteAddr, method, r.URL.Path)

	err = h.Logger.WriteLog(log)

	if err != nil {
		fmt.Printf("Error: %s\n", err)
	}

	switch method {
	case methods.GET:

		task, ok := h.Store.Get(id)

		if !ok {
			resp := data.NewResponseWithData(rw, statustemplate.NotFound404(), "Null")
			rw.WriteHeader(404)
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(rw, statustemplate.OK200(), task)
		rw.WriteHeader(200)
		rw.Write(resp)

	case methods.DELETE:

		var status statustemplate.Status

		err := h.Store.Delete(id)

		if err != nil {

			if err.Error() == "Internal Server Error" {
				status = statustemplate.InternalServerError500()
			} else {
				status = statustemplate.NotFound404()
			}

			resp := data.NewResponseStatus(rw, status)
			rw.WriteHeader(status.Status)
			rw.Write(resp)

			return

		}

		resp := data.NewResponseStatus(rw, statustemplate.OK200())
		rw.WriteHeader(200)
		rw.Write(resp)

	case methods.PUT:

		var newTask models.Task

		body, err := io.ReadAll(r.Body)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.InternalServerError500())
			rw.WriteHeader(500)
			rw.Write(resp)
		}

		err = json.Unmarshal(body, &newTask)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.InternalServerError500())
			rw.WriteHeader(500)
			rw.Write(resp)
			return
		}

		if !data.InputDataIsValid(&newTask) {
			resp := data.NewResponseStatus(rw, statustemplate.BadRequest400())
			rw.WriteHeader(400)
			rw.Write(resp)
			return
		}

		task, err := h.Store.Update(id, &newTask)

		if err != nil {
			resp := data.NewResponseStatus(rw, statustemplate.BadRequest400())
			rw.WriteHeader(404)
			rw.Write(resp)
			return
		}

		resp := data.NewResponseWithData(rw, statustemplate.OK200(), task)
		rw.WriteHeader(200)
		rw.Write(resp)

	default:
		resp := data.NewResponseStatus(rw, statustemplate.MethodNotAllowed405())
		rw.WriteHeader(405)
		rw.Write(resp)
	}

}
