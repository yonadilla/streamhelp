package auth

import "golang.org/x/crypto/bcrypt"

func ComparePassword(hashed string, plain []byte) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hashed), plain)
	return  nil == err
}