package sdk

import (
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

// トークンの生成
func GenerateJWT(userID uuid.UUID) (string, error) {
	key := os.Getenv("JWT_SECRET")
	if key == "" {
		return "", fmt.Errorf("JWT_SECRET is not set")
	}

	t := jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": userID.String(),
			"exp": jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		})
	s, err := t.SignedString([]byte(key))
	if err != nil {
		return "", err
	}
	return s, nil
}

func jwtKeyFunc(t *jwt.Token) (interface{}, error) {
	if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
		return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
	}

	key := os.Getenv("JWT_SECRET")
	if key == "" {
		return nil, fmt.Errorf("JWT_SECRET is not set")
	}
	return []byte(key), nil
}

// 認証
func ValidateJWT(token string) (uuid.UUID, error) {
	t, err := jwt.Parse(token, jwtKeyFunc)
	if err != nil {
		return uuid.Nil, err
	}

	if !t.Valid {
		return uuid.Nil, fmt.Errorf("invalid token")
	}

	if claims, ok := t.Claims.(jwt.MapClaims); ok {
		sub, ok := claims["sub"].(string)
		if !ok || sub == "" {
			return uuid.Nil, fmt.Errorf("invalid sub claim")
		}
		return uuid.MustParse(sub), nil
	}
	return uuid.Nil, fmt.Errorf("invalid token claims")
}

// これは解凍して contextに入れる
func ParseToken(token string) (uuid.UUID, error) {
	t, err := jwt.Parse(token, jwtKeyFunc)
	if err != nil {
		return uuid.Nil, err
	}
	if claims, ok := t.Claims.(jwt.MapClaims); ok && t.Valid {
		sub, ok := claims["sub"].(string)
		if !ok || sub == "" {
			return uuid.Nil, fmt.Errorf("invalid sub claim")
		}
		return uuid.MustParse(sub), nil
	}
	return uuid.Nil, fmt.Errorf("invalid token claims")
}
