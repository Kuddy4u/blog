package utils

import "golang.org/x/crypto/bcrypt"

func HashPassword(password string) (string, error) {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func ComparePasswords(plainPass, HashedPass string) error {
	err := bcrypt.CompareHashAndPassword([]byte(HashedPass), []byte(plainPass))
	if err != nil {
		return err
	}

	return nil
}