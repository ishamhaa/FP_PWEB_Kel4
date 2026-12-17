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
	ErrForbidden                = errors.New("you do not have permission to access this resource")
	ErrCannotEditUser           = fmt.Errorf("%w: administrator is not allowed to edit user account", ErrForbidden)
	ErrDuplicate                = errors.New("duplicate value")
	ErrMidtransOrderNotFound    = errors.New("midtrans oder_id not found")
	ErrInvalidMidtransSignature = errors.New("midtrans signature key is not valid")
	ErrInUse                    = errors.New("data is still in use")
	ErrInvalidParam             = errors.New("url parameter is not valid")
	ErrBadRequest               = errors.New("invalid request")
	ErrRoomNotAvailable         = errors.New("room is not available for reservation")
)

func ErrDuplicateValue(field string) error {
	return fmt.Errorf("%w: %s already exists", ErrDuplicate, field)
}

func ErrInvalidParams(s string) error {
	return fmt.Errorf("%s %w", s, ErrInvalidParam)
}

func ErrInUseBy(what string) error {
	return fmt.Errorf("%w by %s", ErrInUse, what)
}
