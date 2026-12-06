package models

import "errors"

var (
	ErrNotFound          = errors.New("data not found")
	ErrInvalidCredential = errors.New("wrong identity or password")
	ErrInvalidToken      = errors.New("token specified is not valid")
)

func ErrDuplicateValue(s string) error {
	return errors.New(s + " already exist in the database")
}
