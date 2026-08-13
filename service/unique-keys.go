package service

import (
	"crypto/rand"
	"encoding/base64"
)

func GenerateKey(length int) (string, error) {
	bytelength := (length * 3) / 4
	if bytelength == 0 {
		bytelength = 1
	}
	bytes := make([]byte, bytelength)

	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}

	str := base64.RawURLEncoding.EncodeToString(bytes)

	if len(str) > length {
		return str[:length], nil
	}

	return str, nil
}
