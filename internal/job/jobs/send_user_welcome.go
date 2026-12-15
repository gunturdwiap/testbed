package jobs

import (
	"context"
	"encoding/json/v2"
	"time"

	"github.com/gunturdwiap/testbed/internal/auth"
	"github.com/gunturdwiap/testbed/internal/job"
	"github.com/gunturdwiap/testbed/internal/mailer"
	"github.com/gunturdwiap/testbed/internal/mailer/templates"
	"github.com/gunturdwiap/testbed/internal/models"
	"github.com/gunturdwiap/testbed/internal/store"
)

const sendWelcomeEmail job.Type = "send_welcome_email"

type SendWelcomeEmailPayload struct {
	UserID int64 `json:"user_id"`
}

func (SendWelcomeEmailPayload) Type() job.Type {
	return sendWelcomeEmail
}

type SendWelcomeEmailHandler struct {
	users  *store.UserStore
	tokens *store.TokenStore
	mailer *mailer.Mailer
}

func NewSendWelcomeEmailHandler(users *store.UserStore, tokens *store.TokenStore, mailer *mailer.Mailer) *SendWelcomeEmailHandler {
	return &SendWelcomeEmailHandler{
		users:  users,
		tokens: tokens,
		mailer: mailer,
	}
}

func (s *SendWelcomeEmailHandler) Type() job.Type {
	return sendWelcomeEmail
}

func (s *SendWelcomeEmailHandler) Handle(ctx context.Context, raw []byte) error {
	var p SendWelcomeEmailPayload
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

	token, plaintext := auth.NewToken(user.ID, 24*time.Hour, models.ScopeActivation)
	if err := s.tokens.Insert(ctx, &token); err != nil {
		return err
	}

	return s.mailer.Send(ctx, user.Email, templates.UserWelcome{
		Username:        user.Name,
		ActivationToken: plaintext,
	})
}
