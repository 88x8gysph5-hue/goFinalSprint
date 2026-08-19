package api

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type LoginRequest struct {
	Password string `json:"password"`
}

type SigninResponse struct {
	Token string `json:"token"`
}

var (
	ErrInvalidPassword = errors.New("Неверный пароль")
	ErrNoPassword      = errors.New("аутентификация отключена: TODO_PASSWORD не задан")
	ErrNoSecretKey     = errors.New("не задан секретный ключ SECRET_KEY")
	ErrAuthRequired    = errors.New("authentication required")
	ErrInvalidToken    = errors.New("недействительный токен")
	ErrStalePassword   = errors.New("пароль изменился, войдите заново")
)

var validMethods = []string{"HS256"}

type Claims struct {
	PasswordHash string `json:"ph"`
	jwt.RegisteredClaims
}

func passwordHash(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}

func createToken(password string) (string, error) {
	pass := os.Getenv("TODO_PASSWORD")
	if len(pass) == 0 {
		return "", ErrNoPassword
	}
	if pass != password {
		return "", ErrInvalidPassword
	}
	secretKey := os.Getenv("SECRET_KEY")
	if len(secretKey) == 0 {
		return "", ErrNoSecretKey
	}
	now := time.Now()
	claims := Claims{
		PasswordHash: passwordHash(pass),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour * 8)),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signedToken, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}
	return signedToken, nil
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 2<<10)
	var login LoginRequest
	if err := json.NewDecoder(r.Body).Decode(&login); err != nil {
		writeJSON(w, http.StatusBadRequest, ErrorResponse{Error: err.Error()})
		return
	}
	token, err := createToken(login.Password)
	if err != nil {
		if errors.Is(err, ErrInvalidPassword) {
			writeJSON(w, http.StatusUnauthorized, ErrorResponse{Error: err.Error()})
			return
		}
		writeJSON(w, http.StatusInternalServerError, ErrorResponse{Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, SigninResponse{Token: token})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			next(w, r)
			return
		}
		cookie, err := r.Cookie("token")
		if err != nil {
			http.Error(w, ErrAuthRequired.Error(), http.StatusUnauthorized)
			return
		}
		var claims Claims
		token, err := jwt.ParseWithClaims(cookie.Value, &claims, func(t *jwt.Token) (any, error) {
			secretKey := os.Getenv("SECRET_KEY")
			if len(secretKey) == 0 {
				return nil, ErrNoSecretKey
			}
			return []byte(secretKey), nil
		}, jwt.WithValidMethods(validMethods))
		if err != nil || !token.Valid {
			http.Error(w, ErrInvalidToken.Error(), http.StatusUnauthorized)
			return
		}
		if !hmac.Equal([]byte(passwordHash(pass)), []byte(claims.PasswordHash)) {
			http.Error(w, ErrStalePassword.Error(), http.StatusUnauthorized)
			return
		}
		next(w, r)
	})
}
