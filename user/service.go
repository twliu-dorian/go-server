package user

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct {
	store      *Store
	tokens     TokenIssuer // from token.go
	BcryptCost int         // e.g., 12
}

func NewService(store *Store, issuer TokenIssuer) *Service {
	return &Service{store: store, tokens: issuer, BcryptCost: 12}
}

var (
	ErrDuplicateEmail     = errors.New("email already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
)

func (s *Service) CreateUser(ctx context.Context, in *CreateUserReq) (*User, error) {
	now := time.Now().UTC()
	id := uuid.NewString()

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), s.BcryptCost)
	if err != nil {
		return nil, err
	}

	u := &User{
		ID:           id,
		Name:         in.Name,
		Email:        in.Email,
		PasswordHash: string(hash),
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	if err := s.store.CreateUser(ctx, u); err != nil {
		// you can pattern-match UNIQUE constraint here and map to ErrDuplicateEmail
		return nil, err
	}
	// never return PasswordHash to clients (json:"-" handles it)
	return u, nil
}

func (s *Service) ListUsers(ctx context.Context) ([]*User, error) {
	return s.store.ListUsers(ctx)
}

func (s *Service) GetUser(ctx context.Context, id string) (*User, error) {
	return s.store.GetUser(ctx, id)
}

func (s *Service) DeleteUser(ctx context.Context, id string) (bool, error) {
	return s.store.DeleteUser(ctx, id)
}

func (s *Service) Authenticate(ctx context.Context, email, password string) (*User, string, error) {
	u, err := s.store.GetUserByEmail(ctx, email)
	if err != nil || u == nil {
		return nil, "", ErrInvalidCredentials
	}
	if err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password)); err != nil {
		return nil, "", ErrInvalidCredentials
	}
	tok, err := s.tokens.Issue(u.ID)
	if err != nil {
		return nil, "", err
	}
	return u, tok, nil
}
