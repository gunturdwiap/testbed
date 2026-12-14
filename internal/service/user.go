package service

import (
	"context"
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
	permissions *store.PermissionStore
}

func NewUser(
	txer *store.Transactor,
	logger *slog.Logger,
	jobq *job.Queue,
	users *store.UserStore,
	permissions *store.PermissionStore,
) *UserService {
	return &UserService{
		txer:        txer,
		logger:      logger,
		jobq:        jobq,
		users:       users,
		permissions: permissions,
	}
}

func (s *UserService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		s.logger.Error(err.Error())
		return nil, err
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
		return nil, err
	}

	return &user, nil
}
