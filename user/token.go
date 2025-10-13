package user

import (
	"crypto/rand"
	"encoding/base64"
)

type TokenIssuer interface {
	Issue(userID string) (string, error)
}

type OpaqueTokenIssuer struct{}

func NewOpaqueTokenIssuer() *OpaqueTokenIssuer { return &OpaqueTokenIssuer{} }

func (i *OpaqueTokenIssuer) Issue(_ string) (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
