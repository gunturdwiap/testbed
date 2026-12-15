package service

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/gunturdwiap/testbed/internal/auth"
	"github.com/gunturdwiap/testbed/internal/job"
	"github.com/gunturdwiap/testbed/internal/job/jobs"
	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/gunturdwiap/testbed/internal/store"
)

type UserService struct {
	txer        *store.Transactor
	logger      *slog.Logger
	jobq        *job.Queue
	users       *store.UserStore
	tokens      *store.TokenStore
	permissions *store.PermissionStore
}

func NewUser(
	txer *store.Transactor,
	logger *slog.Logger,
	jobq *job.Queue,
	users *store.UserStore,
	tokens *store.TokenStore,
	permissions *store.PermissionStore,
) *UserService {
	return &UserService{
		txer:        txer,
		logger:      logger,
		jobq:        jobq,
		users:       users,
		tokens:      tokens,
		permissions: permissions,
	}
}

func (s *UserService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, fmt.Errorf("register user: %w", err)
	}

	user := models.User{
		Name:         name,
		Email:        email,
		PasswordHash: passwordHash,
	}

	err = s.txer.Run(ctx, func(ctx context.Context) error {
		if err := s.users.Insert(ctx, &user); err != nil {
			return err
		}

		if err := s.permissions.AddForUser(ctx, user.ID, models.PermissionRead, models.PermissionWrite); err != nil {
			return err
		}

		if err := s.jobq.Enqueue(ctx, jobs.SendWelcomeEmailPayload{
			UserID: user.ID,
		}); err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("register user: %w", err)
	}

	return &user, nil
}

func (s *UserService) Activate(ctx context.Context, token string) error {
	err := s.txer.Run(ctx, func(ctx context.Context) error {
		user, err := s.users.GetForToken(ctx, models.ScopeActivation, token)
		if err != nil {
			return err
		}

		user.Activated = true
		if err := s.users.Update(ctx, user); err != nil {
			return err
		}

		return s.tokens.DeleteAllForUser(ctx, models.ScopeActivation, user.ID)
	})
	if err != nil {
		return fmt.Errorf("activate user: %w", err)
	}

	return nil
}

func (s *UserService) UpdatePassword(ctx context.Context, token, newPassword string) error {
	passwordHash, err := auth.HashPassword(newPassword)
	if err != nil {
		s.logger.Error(err.Error())
		return fmt.Errorf("update password: %w", err)
	}

	err = s.txer.Run(ctx, func(ctx context.Context) error {
		user, err := s.users.GetForToken(ctx, models.ScopePasswordReset, token)
		if err != nil {
			return err
		}

		user.PasswordHash = passwordHash
		if err := s.users.Update(ctx, user); err != nil {
			return err
		}

		return s.tokens.DeleteAllForUser(ctx, models.ScopePasswordReset, user.ID)
	})
	if err != nil {
		return fmt.Errorf("update password: %w", err)
	}

	return nil
}
