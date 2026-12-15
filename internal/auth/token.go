package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"time"

	"github.com/gunturdwiap/testbed/internal/models"
)

func HashToken(plaintext string) []byte {
	hash := sha256.Sum256([]byte(plaintext))
	return hash[:]
}

func NewToken(userID int64, ttl time.Duration, scope models.TokenScope) (models.Token, string) {
	plaintext := rand.Text()

	return models.Token{
		Hash:   HashToken(plaintext),
		UserID: userID,
		Expiry: time.Now().Add(ttl),
		Scope:  scope,
	}, plaintext
}
