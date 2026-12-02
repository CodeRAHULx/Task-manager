package services

import "taskmanager/models"

type TaskService struct {
	tasks  []models.Task
	nextID int
}

func NewTaskService() *TaskService {
	return &TaskService{nextID: 1}
}

func (s *TaskService) AddTask(title, description string) models.Task {
	t := models.Task{ID: s.nextID, Title: title, Description: description, Status: "pending"}
	s.nextID++
	s.tasks = append(s.tasks, t)
	return t
}

func (s *TaskService) GetTasks() []models.Task {
	return s.tasks
}
