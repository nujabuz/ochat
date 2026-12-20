package entity

import "errors"

var (
	// User Errors
	ErrInvalidUsername   = errors.New("invalid username")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")

	// Channel errors
	ErrChannelAlreadyExists = errors.New("channel already exists")

	// Common Errors
	ErrUnauthorized = errors.New("unauthorized")
)
