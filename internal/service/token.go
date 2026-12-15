package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/gunturdwiap/testbed/internal/auth"
	"github.com/gunturdwiap/testbed/internal/job"
	"github.com/gunturdwiap/testbed/internal/job/jobs"
	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/gunturdwiap/testbed/internal/store"
)

const authenticationTokenTTL = 24 * time.Hour

type TokenService struct {
	logger *slog.Logger
	jobq   *job.Queue
	users  *store.UserStore
	tokens *store.TokenStore
}

func NewToken(logger *slog.Logger, tokens *store.TokenStore) *TokenService {
	return &TokenService{
		logger: logger,
		tokens: tokens,
	}
}

func (s *TokenService) CreateAuthentication(ctx context.Context, email, password string) (*models.Token, string, error) {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrRecordNotFound):
			return nil, "", models.ErrInvalidCredentials
		default:
			return nil, "", fmt.Errorf("create authentication token: %w", err)
		}
	}

	ok, err := auth.VerifyPassword(user.PasswordHash, password)
	if err != nil {
		return nil, "", fmt.Errorf("create authentication token: %w", err)
	}

	if !ok {
		return nil, "", models.ErrInvalidCredentials
	}

	token, plaintext := auth.NewToken(user.ID, authenticationTokenTTL, models.ScopeAuthentication)
	if err := s.tokens.Insert(ctx, &token); err != nil {
		return nil, "", fmt.Errorf("create authentication token: %w", err)

	}

	return &token, plaintext, nil
}

func (s *TokenService) RevokeAuthentication(ctx context.Context, plaintext string) error {
	hash := auth.HashToken(plaintext)

	if err := s.tokens.DeleteByHash(ctx, models.ScopeAuthentication, hash); err != nil {
		switch {
		case errors.Is(err, models.ErrRecordNotFound):
			return err
		default:
			return fmt.Errorf("revoke authentication token: %w", err)
		}
	}

	return nil
}

func (s *TokenService) CreatePasswordReset(ctx context.Context, email string) error {
	user, err := s.users.GetByEmail(ctx, email)
	if err != nil {
		switch {
		case errors.Is(err, models.ErrRecordNotFound):
			return err
		default:
			return fmt.Errorf("create password reset token: %w", err)
		}
	}

	if !user.Activated {
		return models.ErrInactiveUser
	}

	if err := s.jobq.Enqueue(ctx, jobs.SendPasswordResetPayload{
		UserID: user.ID,
	}); err != nil {
		return fmt.Errorf("create password reset token: %w", err)
	}

	return nil
}
