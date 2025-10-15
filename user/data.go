package user

import (
	"context"
	"database/sql"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store { return &Store{db: db} }

// Fill in the function
// CreateUser: create user with given user details
// The function returns the error message (if any)
func (s *Store) CreateUser(ctx context.Context, u *User) error {

}

// Fill in the function
// ListUsers: list all existing users
// The function returns the list of users and the error message (if any)
func (s *Store) ListUsers(ctx context.Context) ([]*User, error) {

}

// Fill in the function
// GetUser: get a user based on id
// The function returns the user got and the error message (if any)
func (s *Store) GetUser(ctx context.Context, id string) (*User, error) {

}

// Fill in the function
// DeleteUser: delete a user based on id
// The function returns the deletion result and the error message (if any)
func (s *Store) DeleteUser(ctx context.Context, id string) (bool, error) {

}

// Fill in the function
// GetUserByEmail: get a used based on email address
// The function returns the authenticated user and the error message (if any)
func (s *Store) GetUserByEmail(ctx context.Context, email string) (*User, error) {

}
