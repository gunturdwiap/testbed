package service

import (
	"context"
	"encoding/json"
	"log/slog"
	"time"

	"github.com/gunturdwiap/testbed/internal/jobs"
	"github.com/gunturdwiap/testbed/internal/mailer/templates"
	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/gunturdwiap/testbed/internal/store"
)

type mailer interface {
	Send(ctx context.Context, recipient string, template templates.Template) error
}

type UserService struct {
	txer        *store.Transactor
	logger      *slog.Logger
	jobq        *jobs.Queue
	mailer      mailer
	users       *store.UserStore
	permissions *store.PermissionStore
	tokens      *store.TokenStore
}

func NewUser(
	txer *store.Transactor,
	logger *slog.Logger,
	jobq *jobs.Queue,
	mailer mailer,
	users *store.UserStore,
	permissions *store.PermissionStore,
	tokens *store.TokenStore,
) *UserService {
	return &UserService{
		txer:        txer,
		logger:      logger,
		jobq:        jobq,
		mailer:      mailer,
		users:       users,
		permissions: permissions,
		tokens:      tokens,
	}
}

func (s *UserService) Register(ctx context.Context, name, email, password string) (*models.User, error) {
	user := models.User{
		Name:  name,
		Email: email,
	}
	if err := user.Password.Set(password); err != nil {
		s.logger.Error(err.Error())
		return nil, err
	}

	err := s.txer.Run(ctx, func(ctx context.Context) error {
		if err := s.users.Insert(ctx, &user); err != nil {
			return err
		}

		if err := s.permissions.AddForUser(ctx, user.ID, models.PermissionRead, models.PermissionWrite); err != nil {
			return err
		}

		if err := s.jobq.Enqueue(ctx, models.SendWelcomeEmail, models.SendWelcomeEmailPayload{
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

func (s *UserService) HandleSendWelcomeEmail(ctx context.Context, raw []byte) error {
	var p models.SendWelcomeEmailPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}

	user, err := s.users.Get(ctx, p.UserID)
	if err != nil {
		return err
	}
	if user.Activated {
		return nil
	}

	token := models.NewToken(user.ID, 24*time.Hour, models.ScopeActivation)
	if err := s.tokens.Insert(ctx, &token); err != nil {
		return err
	}

	return s.mailer.Send(ctx, user.Email, templates.UserWelcome{
		UserID:          user.ID,
		ActivationToken: token.Plaintext,
	})
}
