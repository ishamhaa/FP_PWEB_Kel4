package utils

import (
	"crypto/rand"
	"math/big"
)

func FakeToken(length int) (string, error) {
	const (
		prefix  = "fake-tok-"
		charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	)

	result := make([]byte, length)

	for i := range result {
		index, err := rand.Int(rand.Reader, big.NewInt(int64(len(charset))))
		if err != nil {
			return "", err
		}

		result[i] = charset[index.Int64()]
	}

	return prefix + string(result), nil
}
