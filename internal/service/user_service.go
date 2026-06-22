package service

import (
	"fmt"
	"time"
	"todo-app/internal/domain"
	"todo-app/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func (s *UserService) CreateUser(req *domain.CreateUserRequest) (*domain.User, error) {
	if req.Name == "" || req.FirstName == "" || req.LastName == "" {
		return nil, fmt.Errorf("Вы указали пустые поля")
	}
	if req.Age < 0 {
		return nil, fmt.Errorf("Возраст не может быть отрицательным")
	}
	if req.Age > 150 {
		return nil, fmt.Errorf("Возраст не может быть больше 150")
	}

	user := &domain.User{
		Name:      req.Name,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Age:       req.Age,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err := s.repo.CreateUser(user)
	if err != nil {
		return nil, fmt.Errorf("Не удалось создать пользователя: %w", err)
	}

	return user, nil
}

func (s *UserService) GetUserByID(id int) (*domain.User, error) {

	user, err := s.repo.GetUserById(id)

	if err != nil {
		return nil, fmt.Errorf("failed to get User: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf("user with id %d not found", id)
	}

	return user, nil
}

func (s *UserService) UpdateUser(id int, req *domain.UpdateUserRequest) (*domain.User, error) {
	user, err := s.repo.GetUserById(id)

	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, fmt.Errorf("user with id %d not found", id)
	}

	if req.Name != "" {
		user.Name = req.Name
	}
	if req.FirstName != "" {
		user.FirstName = req.FirstName
	}
	if req.LastName != "" {
		user.LastName = req.LastName
	}
	if req.Age != 0 {
		user.Age = req.Age
	}

	err = s.repo.UpdateUser(id, user)

	if err != nil {
		return nil, fmt.Errorf("failed to update User: %w", err)
	}
	return user, nil
}

func (s *UserService) GetAllUsers() ([]domain.User, error) {
	user, err := s.repo.GetAllUsers()
	if err != nil {
		return nil, fmt.Errorf("failed to get users: %w", err)
	}
	return user, nil
}

func (s *UserService) DeleteUser(id int) error {
	err := s.repo.DeleteUser(id)
	if err != nil {
		return fmt.Errorf("failed to delete todo: %w", err)
	}
	return nil
}
