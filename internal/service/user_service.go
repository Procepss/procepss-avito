package service

import (
	"context"
	"errors"
	"time"

	"github.com/aeprotsenko/procepss-avito/internal/model"
	"github.com/aeprotsenko/procepss-avito/internal/repository"
)

type UserService struct {
	repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	r := &UserService{
		repo: repo,
	}
	return r
}

func (s *UserService) CreateUser(ctx context.Context, name, email, password string) (*model.User, error) {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if name == "" || email == "" || password == "" {
		return nil, errors.New("валидация не прошла")
	}

	u := &model.User{
		Name:         name,
		Email:        email,
		PasswordHash: password,
	}

	err := s.repo.Create(ctx, u)

	if err != nil {
		return nil, errors.New("не удалось создать юзера :(, ошибка:" + err.Error())
	}

	return u, nil

}

func (s *UserService) DeleteUser(ctx context.Context, id int64) error {
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if id <= 0 {
		return errors.New("invalid ID")
	}

	err := s.repo.Delete(ctx, id)

	if err != nil {
		return errors.New("не удалось удалить юзера")
	}

	return nil
}
