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

const sendPasswordReset job.Type = "send_password_reset"

type SendPasswordResetPayload struct {
	UserID int64 `json:"user_id"`
}

func (SendPasswordResetPayload) Type() job.Type {
	return sendPasswordReset
}

type SendPasswordResetHandler struct {
	users  *store.UserStore
	tokens *store.TokenStore
	mailer *mailer.Mailer
}

func NewSendPasswordResetHandler(users *store.UserStore, tokens *store.TokenStore, mailer *mailer.Mailer) *SendPasswordResetHandler {
	return &SendPasswordResetHandler{
		users:  users,
		tokens: tokens,
		mailer: mailer,
	}
}

func (s *SendPasswordResetHandler) Type() job.Type {
	return sendPasswordReset
}

func (s *SendPasswordResetHandler) Handle(ctx context.Context, raw []byte) error {
	var p SendPasswordResetPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return err
	}

	user, err := s.users.Get(ctx, p.UserID)
	if err != nil {
		return err
	}
	if !user.Activated {
		return models.ErrInactiveUser
	}

	token, plaintext := auth.NewToken(user.ID, time.Hour, models.ScopePasswordReset)
	if err := s.tokens.Insert(ctx, &token); err != nil {
		return err
	}

	return s.mailer.Send(ctx, user.Email, templates.PasswordReset{
		Username:           user.Name,
		PasswordResetToken: plaintext,
	})
}
