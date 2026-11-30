package storage

import "tasks-api/internal/models"

func NewStorage() MemStorage {

	var storage Storage
	storage.tasks = models.NewModelTaks()

	return &storage

}

func (s *Storage) List() *[]models.Task {

	return &[]models.Task{}

}

func (s *Storage) Create(models.Task) (*models.Task, error) {

	return nil, nil

}

func (s *Storage) Get(id int) (*models.Task, bool) {

	return nil, false

}

func (s *Storage) Update(id int, task models.Task) (*models.Task, error) {

	return nil, nil

}

func (s *Storage) Delete(id int) error {

	return nil

}
