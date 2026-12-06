package models

import "golang.org/x/crypto/bcrypt"

var DummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy-password"), bcrypt.DefaultCost)
