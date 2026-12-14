package models

import "time"

type TokenScope string

const (
	ScopeActivation     TokenScope = "activation"
	ScopeAuthentication TokenScope = "authentication"
	ScopePasswordReset  TokenScope = "password-reset"
)

type Token struct {
	Hash   []byte
	UserID int64
	Expiry time.Time
	Scope  TokenScope
}
