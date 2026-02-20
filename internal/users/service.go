package users

import (
	"errors"
	"strings"
)

var (
	ErrNameRequired  = errors.New("name is required")
	ErrEmailRequired = errors.New("email is required")
	ErrInvalidAge    = errors.New("age must be greater than 0")
	ErrUserNotFound  = errors.New("user not found")
)

type UserStore interface {
	Create(name, email string, age int) User
	GetByID(id int64) (User, bool)
	DeleteByID(id int64) bool
}

type Service struct {
	store UserStore
}

func NewService(store UserStore) *Service {
	return &Service{store: store}
}

func (s *Service) Create(name, email string, age int) (User, error) {
	if strings.TrimSpace(name) == "" {
		return User{}, ErrNameRequired
	}
	if strings.TrimSpace(email) == "" {
		return User{}, ErrEmailRequired
	}
	if age <= 0 {
		return User{}, ErrInvalidAge
	}

	return s.store.Create(name, email, age), nil
}

func (s *Service) GetByID(id int64) (User, error) {
	user, found := s.store.GetByID(id)
	if !found {
		return User{}, ErrUserNotFound
	}
	return user, nil
}

func (s *Service) DeleteByID(id int64) error {
	if deleted := s.store.DeleteByID(id); !deleted {
		return ErrUserNotFound
	}
	return nil
}
