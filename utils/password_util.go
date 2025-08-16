package utils

import (
	"golang.org/x/crypto/bcrypt"
)

type PasswordUtil struct {
}

func NewPassword() *PasswordUtil {
	return &PasswordUtil{}
}

func (p *PasswordUtil) Password(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
