package domain

import "errors"

var (
	ErrURLNotFound    = errors.New("url not found")
	ErrShortCodeTaken = errors.New("short code already taken")
	ErrInvalidURL     = errors.New("invalid url format")
	ErrURLExpired     = errors.New("url has expired")
	ErrUserExists     = errors.New("user already exists")
	ErrInvalidCreds   = errors.New("invalid credentials")
	ErrUnauthorized   = errors.New("unauthorized")
)
