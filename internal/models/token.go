package models

import (
	"crypto/rand"
	"crypto/sha256"
	"time"
)

type TokenScope string

const (
	ScopeActivation     TokenScope = "activation"
	ScopeAuthentication TokenScope = "authentication"
	ScopePasswordReset  TokenScope = "password-reset"
)

type Token struct {
	Plaintext string
	Hash      []byte
	UserID    int64
	Expiry    time.Time
	Scope     TokenScope
}

func NewToken(userID int64, ttl time.Duration, scope TokenScope) Token {
	token := Token{
		Plaintext: rand.Text(),
		UserID:    userID,
		Expiry:    time.Now().Add(ttl),
		Scope:     scope,
	}

	hash := sha256.Sum256([]byte(token.Plaintext))
	token.Hash = hash[:]

	return token
}
