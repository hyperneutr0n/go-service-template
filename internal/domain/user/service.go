package user

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/hyperneutr0n/go-service-template/internal/auth"
	"github.com/hyperneutr0n/go-service-template/internal/response"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type Service struct {
	repo        *Queries
	logger      *slog.Logger
	tokenSecret string
}

func NewService(repo *Queries, logger *slog.Logger, tokenSecret string) *Service {
	return &Service{
		repo:        repo,
		logger:      logger,
		tokenSecret: tokenSecret,
	}
}

type LoginResponse struct {
	User
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
}

func (s *Service) Login(ctx context.Context, username, password string) (LoginResponse, error) {
	user, err := s.repo.FindUserByUsername(ctx, username)
	if err != nil {
		return LoginResponse{}, err
	}

	match, err := auth.CheckHash(password, user.Password)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed matching hash: %w", err)
	}

	if !match {
		return LoginResponse{}, response.NewAPIErr(http.StatusUnauthorized, fmt.Errorf("incorrect email or password"))
	}

	accessToken, err := auth.MakeJWT(user.ID, s.tokenSecret, time.Hour)
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed generating access token: %w", err)
	}

	refreshToken, err := auth.MakeRefreshToken()
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed generating refresh token: %w", err)
	}

	_refreshToken, err := s.repo.CreateRefreshToken(ctx, CreateRefreshTokenParams{
		Token:     refreshToken,
		UserID:    user.ID,
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().Add(60 * 24 * time.Hour).UTC(), Valid: true},
	})
	if err != nil {
		return LoginResponse{}, fmt.Errorf("failed saving refresh token: %w", err)
	}

	return LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: _refreshToken.Token,
	}, nil
}

type RegisterResponse struct {
	User
}

func (s *Service) Register(ctx context.Context, email, username, password string) (RegisterResponse, error) {
	hashedPass, err := auth.HashPasword(password)
	if err != nil {
		return RegisterResponse{}, fmt.Errorf("failed creating hashed password: %w", err)
	}

	user, err := s.repo.CreateUser(ctx, CreateUserParams{
		Email:    email,
		Username: username,
		Password: hashedPass,
	})
	if err != nil {
		return RegisterResponse{}, fmt.Errorf("failed saving user data: %w", err)
	}

	return RegisterResponse{User: user}, nil
}

type RefreshResponse struct {
	AccessToken string `json:"access_token"`
}

func (s *Service) Refresh(ctx context.Context, refreshToken string) (RefreshResponse, error) {
	token, err := s.repo.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return RefreshResponse{}, response.NewAPIErr(http.StatusUnauthorized, fmt.Errorf("invalid refresh token"))
		}
		return RefreshResponse{}, fmt.Errorf("failed getting refresh token: %w", err)
	}

	now := time.Now().UTC()
	if token.RevokedAt.Valid {
		return RefreshResponse{}, response.NewAPIErr(http.StatusUnauthorized, fmt.Errorf("refresh token revoked"))
	}
	if token.ExpiresAt.Time.Before(now) {
		return RefreshResponse{}, response.NewAPIErr(http.StatusUnauthorized, fmt.Errorf("refresh token expired"))
	}

	accessToken, err := auth.MakeJWT(token.UserID, s.tokenSecret, time.Hour)
	if err != nil {
		return RefreshResponse{}, fmt.Errorf("failed generating access token: %w", err)
	}

	return RefreshResponse{AccessToken: accessToken}, nil
}

func (s *Service) Revoke(ctx context.Context, refreshToken string) error {
	token, err := s.repo.GetRefreshToken(ctx, refreshToken)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return response.NewAPIErr(http.StatusUnauthorized, fmt.Errorf("invalid refresh token"))
		}
		return fmt.Errorf("failed getting refresh token: %w", err)
	}

	if token.RevokedAt.Valid {
		return nil
	}

	if err := s.repo.RevokeRefreshToken(ctx, refreshToken); err != nil {
		return fmt.Errorf("failed revoking refresh token: %w", err)
	}

	return nil
}
