package models

func NewTask(ID int, answer Task) *Task {

	var task Task

	task.ID = ID
	task.Done = answer.Done
	task.CreatedAt = answer.CreatedAt
	task.Title = answer.Title

	return &task
}
