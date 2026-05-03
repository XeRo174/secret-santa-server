package utils

import (
	"context"
	"errors"
	"fmt"
	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	if password == "" {
		return "", errors.New("password is empty")
	}
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), 14)
	return string(bytes), err
}

func CheckPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func CheckContextError(ctx context.Context, message string) error {
	if ctx.Err() != nil {
		return fmt.Errorf("запрос превысил время выполнения. Сообщение: %s", message)
	}
	return nil
}

func a() {

}
