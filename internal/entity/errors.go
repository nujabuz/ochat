package entity

import "errors"

var (
	ErrInvalidCredentials = errors.New("invalid credentials")

	ErrNotFound       = errors.New("not found")
	ErrAlreadyExists  = errors.New("already exists")
	ErrInternalServer = errors.New("internal server error")
)
