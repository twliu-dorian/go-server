package user

import (
	"context"
	"errors"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type Service struct{ store *Store }

func NewService(store *Store) *Service { return &Service{store: store} }

func (s *Service) CreateUser(ctx context.Context, in *CreateUserReq) (*User, error) {
	name := strings.TrimSpace(in.Name)
	email := strings.ToLower(strings.TrimSpace(in.Email))
	pass := in.Password

	if name == "" || email == "" || len(pass) < 6 {
		return nil, errors.New("invalid input")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	id := uuid.NewString()
	if err := s.store.CreateWithHash(ctx, id, name, email, string(hash)); err != nil {
		return nil, err
	}

	return &User{ID: id, Name: name, Email: email}, nil
}

func (s *Service) ListUsers(ctx context.Context) ([]User, error) {
	return s.store.List(ctx)
}

func (s *Service) GetUser(ctx context.Context, id string) (*User, error) {
	return s.store.Get(ctx, id)
}

func (s *Service) DeleteUser(ctx context.Context, id string) (bool, error) {
	return s.store.Delete(ctx, id)
}
