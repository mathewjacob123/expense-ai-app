package usecase

import (
    "context"
    "budget-backend/internal/domain"
    "budget-backend/internal/repository"
)

type UserUsecase interface {
    Register(ctx context.Context, user *domain.User) error
    Login(ctx context.Context, email, password string) (*domain.User, error)
}

type userUsecase struct {
    repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
    return &userUsecase{repo}
}

func (u *userUsecase) Register(ctx context.Context, user *domain.User) error {
    return u.repo.CreateUser(ctx, user)
}

func (u *userUsecase) Login(ctx context.Context, email, password string) (*domain.User, error) {
    return u.repo.GetUserByEmail(ctx, email)
}
