package errs

import "errors"

var (
	ErrEventAlreadyExists = errors.New("event already exists")
)
