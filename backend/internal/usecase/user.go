package usecase

import (
	"context"
	"errors"
	"skilllvlup/internal/entity"
	"skilllvlup/internal/usecase/repo"
	"skilllvlup/pkg/hash"
	"skilllvlup/pkg/jwt"
	"strings"
)

type UserUseCase struct {
	repo       repo.UserRepo
	jwtManager *jwt.JWTManager
}

func NewUserUseCase(r repo.UserRepo, jm *jwt.JWTManager) *UserUseCase {
	return &UserUseCase{repo: r, jwtManager: jm}
}

func (u *UserUseCase) Register(ctx context.Context, email, password, name, avatarURL string, preferences []string, secretQuestion, secretAnswer string) (int64, error) {
	hashedPassword, err := hash.HashPassword(password)
	if err != nil {
		return 0, err
	}

	hashedAnswer, err := hash.HashPassword(strings.ToLower(strings.TrimSpace(secretAnswer)))
	if err != nil {
		return 0, err
	}

	user := entity.User{
		Email:          email,
		Password:       hashedPassword,
		Name:           name,
		AvatarURL:      avatarURL,
		Preferences:    preferences,
		SecretQuestion: secretQuestion,
		SecretAnswer:   hashedAnswer,
	}

	return u.repo.Create(ctx, user)
}

func (u *UserUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, entity.ErrUserNotFound) {
			return "", entity.ErrInvalidCredentials
		}
		return "", err
	}

	if !hash.CheckPasswordHash(password, user.Password) {
		return "", entity.ErrInvalidCredentials
	}

	return u.jwtManager.Generate(user.ID)
}

func (u *UserUseCase) GetProfile(ctx context.Context, userID int64) (entity.User, error) {
	return u.repo.GetByID(ctx, userID)
}

func (u *UserUseCase) UpdateProfile(ctx context.Context, userID int64, name, avatarURL *string, preferences []string) error {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if name != nil {
		user.Name = *name
	}
	if avatarURL != nil {
		user.AvatarURL = *avatarURL
	}
	if preferences != nil {
		user.Preferences = preferences
	}

	return u.repo.Update(ctx, user)
}

func (u *UserUseCase) DeleteProfile(ctx context.Context, userID int64, secretAnswer string) error {
	user, err := u.repo.GetByID(ctx, userID)
	if err != nil {
		return err
	}

	if !hash.CheckPasswordHash(strings.ToLower(strings.TrimSpace(secretAnswer)), user.SecretAnswer) {
		return errors.New("invalid secret answer")
	}

	return u.repo.Delete(ctx, userID)
}

// Функционал восстановления пароля
func (u *UserUseCase) GetSecretQuestion(ctx context.Context, email string) (string, error) {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return "", err
	}
	return user.SecretQuestion, nil
}

func (u *UserUseCase) ResetPassword(ctx context.Context, email, secretAnswer, newPassword string) error {
	user, err := u.repo.GetByEmail(ctx, email)
	if err != nil {
		return err
	}

	if !hash.CheckPasswordHash(strings.ToLower(strings.TrimSpace(secretAnswer)), user.SecretAnswer) {
		return errors.New("invalid secret answer")
	}

	newHashedPassword, err := hash.HashPassword(newPassword)
	if err != nil {
		return err
	}

	user.Password = newHashedPassword
	return u.repo.Update(ctx, user)
}
