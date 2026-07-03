package tests

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("Error hasheando contraseña: %v", err)
	}
	if hash == password {
		t.Error("El hash no debe ser igual a la contraseña original")
	}
	if len(hash) == 0 {
		t.Error("El hash no debe estar vacío")
	}
}

func TestCheckPassword(t *testing.T) {
	password := "testpassword123"
	hash, err := hashPassword(password)
	if err != nil {
		t.Fatalf("Error hasheando contraseña: %v", err)
	}
	if !checkPassword(password, hash) {
		t.Error("La contraseña debe coincidir con el hash")
	}
	if checkPassword("wrongpassword", hash) {
		t.Error("Una contraseña incorrecta no debe coincidir con el hash")
	}
}

// Helpers usados solo en tests
func hashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

func checkPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}
