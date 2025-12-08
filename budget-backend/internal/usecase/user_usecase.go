package usecase

import (
	"budget-backend/internal/domain"
	"budget-backend/internal/repository"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type UserUsecase interface {
	Register(ctx context.Context, user *domain.User) error
	Login(ctx context.Context, email, password string) (*domain.User, error)
	LoginWithToken(ctx context.Context, email, password string) (string, *domain.User, error)
}

type userUsecase struct {
	repo      repository.UserRepository
	jwtSecret string
}

func NewUserUsecase(repo repository.UserRepository, jwtSecret string) UserUsecase {
	return &userUsecase{repo: repo, jwtSecret: jwtSecret}
}

// ------------------ Register ------------------
func (u *userUsecase) Register(ctx context.Context, user *domain.User) error {
	// Check duplicate email
	existing, _ := u.repo.GetUserByEmail(ctx, user.Email)
	if existing != nil && existing.Email != "" {
		return errors.New("email already exists")
	}

	// Hash password
	hashed, err := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)
	if err != nil {
		return errors.New("failed to hash password")
	}
	user.Password = string(hashed)

	// Save user
	return u.repo.CreateUser(ctx, user)
}

// ------------------ Login ------------------
func (u *userUsecase) Login(ctx context.Context, email, password string) (*domain.User, error) {
	user, err := u.repo.GetUserByEmail(ctx, email)
	if err != nil || user == nil {
		return nil, errors.New("invalid email or password")
	}

	// Compare password
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)) != nil {
		return nil, errors.New("invalid email or password")
	}

	return user, nil
}

// usecase/user_usecase.go

func (u *userUsecase) LoginWithToken(ctx context.Context, email, password string) (string, *domain.User, error) {
    user, err := u.Login(ctx, email, password)
    if err != nil {
        return "", nil, err
    }

    // Generate JWT
    claims := jwt.MapClaims{
        "user_id": user.ID.Hex(),
        "exp":     time.Now().Add(24 * time.Hour).Unix(),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString([]byte(u.jwtSecret))
    if err != nil {
        return "", nil, errors.New("failed to generate token")
    }

    fmt.Println("Generated JWT:", tokenString) // ✅ Debug print
    return tokenString, user, nil
}
