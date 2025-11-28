package postgres

import "github.com/rusmanplatd/goravelframework/errors"

var (
	FailedToGenerateDSN = errors.New("failed to generate DSN, please check the database configuration")
	ConfigNotFound      = errors.New("not found database configuration")
)
