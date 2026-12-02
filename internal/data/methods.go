package data

import "encoding/json"

func NewResponseWithData(status int, message string, data any) []byte {

	var newResponse AnswerReq
	newResponse.Status.Status = status
	newResponse.Status.Message = message
	newResponse.Data = data

	resp, _ := json.Marshal(newResponse)

	return resp

}

func NewResponseStatus(status int, message string) []byte {

	var newStatus Status
	newStatus.Status = status
	newStatus.Message = message

	resp, _ := json.Marshal(newStatus)

	return resp

}
