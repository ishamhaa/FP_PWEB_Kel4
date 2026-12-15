package models

import (
	"errors"
	"fmt"
)

var (
	ErrNotFound                 = errors.New("data not found")
	ErrInvalidCredential        = errors.New("wrong identity or password")
	ErrInvalidToken             = errors.New("token specified is not valid")
	ErrNotLogin                 = errors.New("require login")
	ErrNotAdmin                 = errors.New("require admin access")
	ErrNotUser                  = errors.New("require user access")
	ErrDuplicate                = errors.New("duplicate value")
	ErrMidtransOrderNotFound    = errors.New("midtrans oder_id not found")
	ErrInvalidMidtransSignature = errors.New("midtrans signature key is not valid")
	ErrInUse                    = errors.New("data is still in use")
)

func ErrDuplicateValue(field string) error {
	return fmt.Errorf("%w: %s already exists", ErrDuplicate, field)
}
func ErrInvalidParams(s string) error {
	return errors.New(s + " url parameter is not valid")
}
func ErrInUseBy(what string) error {
	return fmt.Errorf("%w by %s", ErrInUse, what)
}
