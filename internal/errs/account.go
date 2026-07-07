package errs

import "errors"

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists")

	ErrAccountUnauthorized = errors.New("invalid login or password")
)
