package jwt

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type auth struct {
	sub      string
	duration int
	secret   string
}

func JwtSecret(secret string) []byte {
	return []byte(secret)
}

func New(sub, secret string, duration int) *auth {

	return &auth{
		sub:      sub,
		duration: duration,
		secret:   secret,
	}
}

func (a auth) GenerateToken() (string, error) {

	claims := jwt.MapClaims{
		"sub": a.sub,
		"exp": time.Now().Add(time.Duration(a.duration) * time.Hour).Unix(),
		"iat": time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(JwtSecret(a.secret))
}