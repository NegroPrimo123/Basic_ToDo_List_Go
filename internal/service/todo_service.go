package service

import (
	"fmt"
	"todo-app/internal/domain"
	"todo-app/internal/repository"
)

type TodoService struct {
	repo *repository.TodoRepository
}

func NewTodoService(repo *repository.TodoRepository) *TodoService {
	return &TodoService{repo: repo}
}

func (s *TodoService) CreateTodo(req *domain.CreateTodoRequest) (*domain.Todo, error) {
	todo := &domain.Todo{
		Title:       req.Title,
		Description: req.Description,
		Completed:   false,
	}
	err := s.repo.Create(todo)
	if err != nil {
		return nil, fmt.Errorf("failed to create todo: %w", err)
	}
	return todo, nil
}

func (s *TodoService) GetAllTodos() ([]domain.Todo, error) {
	todos, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("failed to get todos: %w", err)
	}
	return todos, nil
}

func (s *TodoService) GetTodoByID(id int) (*domain.Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("failed to get todo: %w", err)
	}
	if todo == nil {
		return nil, fmt.Errorf("todo with id %d not found", id)
	}
	return todo, nil
}

func (s *TodoService) UpdateTodo(id int, req *domain.UpdateTodoRequest) (*domain.Todo, error) {
	todo, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}
	if todo == nil {
		return nil, fmt.Errorf("todo with id %d not found", id)
	}

	if req.Title != "" {
		todo.Title = req.Title
	}
	if req.Description != "" {
		todo.Description = req.Description
	}
	if req.Completed != nil {
		todo.Completed = *req.Completed
	}

	err = s.repo.Update(id, todo)
	if err != nil {
		return nil, fmt.Errorf("failed to update todo: %w", err)
	}
	return todo, nil
}

func (s *TodoService) DeleteTodo(id int) error {
	err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	return nil
}

func (s *TodoService) ToggleComplete(id int) (*domain.Todo, error) {
	err := s.repo.ToggleComplete(id)
	if err != nil {
		return nil, err
	}
	return s.repo.GetByID(id)
}
