package jwt_test

import (
	"testing"

	"gate_ws/app/internal/lib/jwt"

	jwtLib "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
)

func TestJwtSecret(t *testing.T) {
	secret := "my_secret_key"
	expected := []byte(secret)

	result := jwt.JwtSecret(secret)

	assert.Equal(t, expected, result)
}

func TestNew(t *testing.T) {
	sub := "test_subject"
	secret := "test_secret"
	duration := 24

	result := jwt.New(sub, secret, duration)

	assert.NotNil(t, result)
	// Так как auth - это приватная структура, мы не можем напрямую проверить поля
	// Но мы можем проверить, что объект создался и можем вызвать методы
}

func TestAuth_GenerateToken(t *testing.T) {
	sub := "test_subject"
	secret := "test_secret"
	duration := 1 // 1 hour

	auth := jwt.New(sub, secret, duration)
	tokenString, err := auth.GenerateToken()

	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// Проверим, что токен может быть расшифрован
	token, err := jwtLib.ParseWithClaims(tokenString, jwtLib.MapClaims{}, func(token *jwtLib.Token) (interface{}, error) {
		return jwt.JwtSecret(secret), nil
	})

	assert.NoError(t, err)
	assert.True(t, token.Valid)

	// Проверим содержимое токена
	claims, ok := token.Claims.(jwtLib.MapClaims)
	assert.True(t, ok)

	assert.Equal(t, sub, claims["sub"])
	assert.NotNil(t, claims["exp"])
	assert.NotNil(t, claims["iat"])
}

func TestAuth_GenerateToken_Expired(t *testing.T) {
	sub := "test_subject"
	secret := "test_secret"
	duration := -1 // отрицательная длительность для создания просроченного токена

	auth := jwt.New(sub, secret, duration)
	tokenString, err := auth.GenerateToken()

	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// Проверим, что токен просрочен
	token, err := jwtLib.ParseWithClaims(tokenString, jwtLib.MapClaims{}, func(token *jwtLib.Token) (interface{}, error) {
		return jwt.JwtSecret(secret), nil
	})

	// Ошибка ожидается, так как токен просрочен
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "token is expired")
	assert.False(t, token.Valid) // токен должен быть недействительным из-за истечения срока
}

func TestAuth_GenerateToken_InvalidSecret(t *testing.T) {
	sub := "test_subject"
	secret := "test_secret"
	anotherSecret := "another_secret"
	duration := 24

	auth := jwt.New(sub, secret, duration)
	tokenString, err := auth.GenerateToken()

	assert.NoError(t, err)
	assert.NotEmpty(t, tokenString)

	// Попробуем расшифровать токен с другим секретом
	token, err := jwtLib.ParseWithClaims(tokenString, jwtLib.MapClaims{}, func(token *jwtLib.Token) (interface{}, error) {
		return jwt.JwtSecret(anotherSecret), nil
	})

	// Ожидаем ошибку из-за неправильного подписания токена
	assert.Error(t, err)
	// Токен может быть возвращен, но помечен как недействительный
	if token != nil {
		assert.False(t, token.Valid)
	}
}
