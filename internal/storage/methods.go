package storage

import (
	"errors"
	"fmt"
	"tasks-api/internal/models"
)

func NewStorage() MemStorage {

	var storage Storage
	return &storage

}

func (s *Storage) List() []models.Task {

	return s.tasks

}

func (s *Storage) Create(task *models.Task) (*models.Task, error) {

	s.isBlocked = true
	s.tasks = append(s.tasks, *task)
	s.lastID++
	s.isBlocked = false

	return task, nil

}

func (s *Storage) Get(id int) (*models.Task, bool) {

	result := findTask(s, id)

	if result == nil {
		return nil, false
	}

	return result, true

}

func (s *Storage) Update(id int, task *models.Task) (*models.Task, error) {

	err := taskExists(s)

	if err != nil {
		return nil, err
	}

	oldTask := findTask(s, id)

	if oldTask == nil {
		textError := fmt.Sprintf("The task with ID %d does not exist.\n", id)
		return oldTask, errors.New(textError)
	}

	oldTask.CreatedAt = task.CreatedAt
	oldTask.Done = task.Done
	oldTask.Title = task.Title

	return oldTask, nil

}

func (s *Storage) Delete(id int) error {

	err := taskExists(s)

	if err != nil {
		return err
	}

	if findTask(s, id) == nil {
		textError := fmt.Sprintf("The task with ID %d does not exist.\n", id)
		return errors.New(textError)
	}

	result := delete(s, id)

	if !result {
		return errors.New("Internal Server Error")
	}

	return nil

}

func (s *Storage) StorageIsBlocked() bool {

	return s.isBlocked == true

}

func (s *Storage) GetLastID() int {

	return s.lastID

}

func taskExists(s *Storage) error {

	countTasks := len(s.List())

	if countTasks == 0 {
		return errors.New("The task was not found.")
	}

	return nil

}

func delete(s *Storage, id int) bool {

	var newSlice []models.Task

	for _, task := range s.tasks {

		if id != task.ID {
			newSlice = append(newSlice, task)
		}

	}

	s.tasks = newSlice

	result := findTask(s, id)

	if result != nil {
		return false
	}

	return true

}

func findTask(s *Storage, id int) *models.Task {

	for i := range s.tasks {

		if id == s.tasks[i].ID {
			return &s.tasks[i]
		}

	}

	return nil

}
