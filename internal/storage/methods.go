package storage

import (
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

	s.tasks = append(s.tasks, *task)

	return task, nil

}

func (s *Storage) Get(id int) (*models.Task, bool) {

	return nil, false

}

func (s *Storage) Update(id int, task *models.Task) (*models.Task, error) {

	return nil, nil

}

func (s *Storage) Delete(id int) error {

	return nil

}
