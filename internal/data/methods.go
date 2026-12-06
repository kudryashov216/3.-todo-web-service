package data

import (
	"encoding/json"
	"net/http"
	"strings"
	"tasks-api/internal/models"
	"tasks-api/statustemplate"
	"time"
)

func NewResponseWithData(rw http.ResponseWriter, status statustemplate.Status, data any) []byte {

	setHTTPJSONHeaders(rw)

	var newResponse AnswerReq
	newResponse.Status.Status = status.Status
	newResponse.Status.Message = status.Message
	newResponse.Data = data

	resp, _ := json.Marshal(newResponse)

	return resp

}

func NewResponseStatus(rw http.ResponseWriter, status statustemplate.Status) []byte {

	setHTTPJSONHeaders(rw)

	var newStatus Status
	newStatus.Status = status.Status
	newStatus.Message = status.Message

	resp, _ := json.Marshal(newStatus)

	return resp

}

func InputDataIsValid(inputData *models.Task) bool {

	if strings.TrimSpace(inputData.Title) == "" {
		return false
	}

	if strings.TrimSpace(inputData.CreatedAt) != "" {

		t, err := time.Parse(time.RFC3339, inputData.CreatedAt)

		if err != nil {
			return false
		}

		inputData.CreatedAt = t.Format(time.RFC3339)

	}

	return true

}

func setHTTPJSONHeaders(rw http.ResponseWriter) {

	headers := rw.Header()
	headers.Set("Content-Type", "application/json")

}
