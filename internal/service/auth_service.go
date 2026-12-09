package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"reservation/internal/model"
	"reservation/internal/repository"

	"golang.org/x/crypto/bcrypt"
)

var (
	ErrInvalidUserInput   = errors.New("name, email, and password are required")
	ErrEmailAlreadyUsed   = errors.New("email already registered")
	ErrInvalidCredentials = errors.New("invalid email or password")
)

type AuthService struct {
	userRepository         *repository.UserRepository
	refreshTokenRepository *repository.RefreshTokenRepository
	jwtService             *JWTService
}

const refreshTokenTTL = 7 * 24 * time.Hour

func NewAuthService(userRepository *repository.UserRepository, refreshTokenRepository *repository.RefreshTokenRepository, jwtService *JWTService) *AuthService {
	return &AuthService{
		userRepository:         userRepository,
		refreshTokenRepository: refreshTokenRepository,
		jwtService:             jwtService,
	}
}

func (s *AuthService) Register(
	ctx context.Context,
	name string,
	email string,
	password string,
) (*model.User, error) {
	name = strings.TrimSpace(name)
	email = strings.TrimSpace(email)

	if name == "" || email == "" || password == "" {
		return nil, ErrInvalidUserInput
	}

	existingUser, err := s.userRepository.FindByEmail(ctx, email)
	if err == nil && existingUser != nil {
		return nil, ErrEmailAlreadyUsed
	}

	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:     name,
		Email:    email,
		Password: string(hashedPassword),
		Role:     model.UserRoleCustomer,
	}

	if err := s.userRepository.Create(ctx, user); err != nil {
		return nil, err
	}

	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email string, password string) (*model.User, string, string, error) {
	email = strings.TrimSpace(email)

	if email == "" || password == "" {
		return nil, "", "", ErrInvalidUserInput
	}

	user, err := s.userRepository.FindByEmail(ctx, email)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, "", "", ErrInvalidCredentials
	}
	if err != nil {
		return nil, "", "", err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return nil, "", "", ErrInvalidCredentials
	}

	accessToken, err := s.jwtService.GenerateAccessToken(user.ID, user.Role)
	if err != nil {
		return nil, "", "", err
	}

	refreshToken, err := generateRefreshToken()
	if err != nil {
		return nil, "", "", err
	}

	refreshTokenRecord := &model.RefreshToken{
		UserID:    user.ID,
		TokenHash: hashRefreshToken(refreshToken),
		ExpiresAt: time.Now().UTC().Add(refreshTokenTTL),
	}

	if err := s.refreshTokenRepository.Create(ctx, refreshTokenRecord); err != nil {
		return nil, "", "", err
	}

	return user, accessToken, refreshToken, nil
}

func (s *AuthService) Refresh(ctx context.Context, rawToken string) (string, string, error) {
	if rawToken == "" {
		return "", "", ErrInvalidRefreshToken
	}

	tokenHash := hashRefreshToken(rawToken)
	now := time.Now().UTC()

	var (
		accessToken     string
		newRefreshToken string
		reuseDetected   bool
	)

	err := s.refreshTokenRepository.WithTransaction(ctx, func(txRepo *repository.RefreshTokenRepository) error {
		oldToken, err := txRepo.FindByHashForUpdate(ctx, tokenHash)
		if err != nil {
			return err
		}

		if oldToken.RevokedAt != nil {
			if oldToken.ReplacedByTokenID != nil {
				if err := txRepo.RevokeFamily(ctx, oldToken.FamilyID, now); err != nil {
					return err
				}

				reuseDetected = true
				return nil
			}

			return ErrInvalidRefreshToken
		}

		if !oldToken.ExpiresAt.After(now) {
			return ErrInvalidRefreshToken
		}

		user, err := s.userRepository.FindByID(ctx, oldToken.UserID)
		if err != nil {
			return err
		}

		accessToken, err = s.jwtService.GenerateAccessToken(user.ID, user.Role)
		if err != nil {
			return err
		}

		newRefreshToken, err = generateRefreshToken()
		if err != nil {
			return err
		}

		newToken := &model.RefreshToken{
			UserID:    oldToken.UserID,
			TokenHash: hashRefreshToken(newRefreshToken),
			FamilyID:  oldToken.FamilyID,
			ExpiresAt: now.Add(refreshTokenTTL),
		}

		if err := txRepo.Create(ctx, newToken); err != nil {
			return err
		}

		return txRepo.RevokeAndReplace(ctx, oldToken.ID, newToken.ID, now)
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", "", ErrInvalidRefreshToken
		}

		return "", "", err
	}

	if reuseDetected {
		return "", "", ErrInvalidRefreshToken
	}

	return accessToken, newRefreshToken, nil
}

func (s *AuthService) Logout(ctx context.Context, rawToken string) error {
	if rawToken == "" {
		return ErrInvalidRefreshToken
	}

	tokenHash := hashRefreshToken(rawToken)
	now := time.Now().UTC()

	err := s.refreshTokenRepository.WithTransaction(ctx, func(txRepo *repository.RefreshTokenRepository) error {
		token, err := txRepo.FindByHashForUpdate(ctx, tokenHash)
		if err != nil {
			return err
		}

		if token.RevokedAt != nil || !token.ExpiresAt.After(now) {
			return ErrInvalidRefreshToken
		}

		return txRepo.RevokeByID(ctx, token.ID, now)
	})

	if errors.Is(err, sql.ErrNoRows) {
		return ErrInvalidRefreshToken
	}

	return err
}
