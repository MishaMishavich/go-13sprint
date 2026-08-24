package auth

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Password struct {
	Pass string `json:"password"`
}

type Claims struct {
	PassHash string `json:"passhash"`
	jwt.RegisteredClaims
}

var passwordEnv string
var secret = []byte("my_secret_key")

func Auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) > 0 {
			cookie, err := r.Cookie("token")
			if err != nil {
				http.Error(w, `{"error":"требуется аутентификация"}`, http.StatusUnauthorized)
				return
			}

			jwtVal := cookie.Value

			claims := &Claims{}
			token, err := jwt.ParseWithClaims(jwtVal, claims, func(token *jwt.Token) (interface{}, error) {
				return secret, nil
			})
			if err != nil {
				http.Error(w, `{"error":"ошибка парсинга токена"}`, http.StatusUnauthorized)
				return
			}

			if !token.Valid {
				http.Error(w, `{"error":"неверный токен"}`, http.StatusUnauthorized)
				return

			}

			hashPass := sha256.Sum256([]byte(secret))
			hashStringPass := hex.EncodeToString(hashPass[:])
			if claims.PassHash != hashStringPass {
				http.Error(w, `{"error":"требуется аутентификация"}`, http.StatusUnauthorized)
				return
			}
		}

		next(w, r)
	})
}

func SignIn(w http.ResponseWriter, r *http.Request) {
	var passValue Password

	err := json.NewDecoder(r.Body).Decode(&passValue)
	if err != nil {
		http.Error(w, `{"error":"неверный запрос"}`, http.StatusBadRequest)
		return
	}

	passwordEnv := os.Getenv("TODO_PASSWORD")

	if passwordEnv == "" || passValue.Pass != passwordEnv {
		http.Error(w, `{"error":"неверный пароль"}`, http.StatusUnauthorized)
		return
	}

	hashPass := sha256.Sum256([]byte(secret))
	hashStringPass := hex.EncodeToString(hashPass[:])
	expiration := time.Now().Add(8 * time.Hour)

	claims := &Claims{
		PassHash: hashStringPass,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expiration),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	tokenString, err := token.SignedString(secret)
	if err != nil {
		http.Error(w, `{"error":"ошибка парсинга токена"}`, http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:    "token",
		Value:   tokenString,
		Expires: expiration,
	})

	json.NewEncoder(w).Encode(map[string]string{"token": tokenString})
}
