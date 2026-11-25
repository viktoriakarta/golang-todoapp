package tasks_service

import (
	"context"
	"fmt"

	"github.com/viktoriakarta/golang-todoapp/internal/core/domain"
)

func (s *TasksService) CreateTask(
	ctx context.Context,
	task domain.Task,
) (domain.Task, error) {
	//1. Validate
	if err := task.Validate(); err != nil {
		return domain.Task{}, fmt.Errorf("validate task domain: %w", err)

	}
	//2. save
	task, err := s.tasksRepository.CreateTask(
		ctx,
		task,
	)
	if err != nil {
		return domain.Task{}, fmt.Errorf("create task: %w", err)
	}
	//newTask
	return task, nil

}
