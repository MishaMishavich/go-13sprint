package tests

import (
	"crypto/sha256"
	"encoding/hex"
	"os"

	"github.com/golang-jwt/jwt/v5"
)

var Port = 7540
var DBFile = "../scheduler.db"
var FullNextDate = true
var Search = false
var Token = generateToken()

func generateToken() string {
	password := os.Getenv("TODO_PASSWORD")
	secret := []byte("my_secret_key")

	hashPass := sha256.Sum256([]byte(password))

	claims := jwt.MapClaims{
		"passhash": hex.EncodeToString(hashPass[:]),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenString, err := token.SignedString(secret)
	if err != nil {
		panic(err)
	}

	return tokenString
}
