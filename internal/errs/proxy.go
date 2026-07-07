package errs

import "errors"

var (
	ErrInvalidProxyType     = errors.New("invalid proxy type")
	ErrInvalidProxySource   = errors.New("invalid proxy source")
	ErrInvalidProxyCountry  = errors.New("invalid proxy country")
	ErrInvalidProxyRotation = errors.New("invalid proxy rotation")

	ErrInvalidProxyScheme      = errors.New("invalid proxy scheme")
	ErrInvalidProxyPort        = errors.New("invalid proxy port")
	ErrInvalidProxyCredentials = errors.New("invalid proxy credentials")

	ErrProxyNotFound = errors.New("proxy not found")
)
