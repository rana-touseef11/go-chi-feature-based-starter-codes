package security

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/rana-touseef11/go-chi-feature-based-starter-codes/internal/config"
)

type CustomClaims struct {
	Role string `json:"role"`
	jwt.RegisteredClaims
}

var jwtSecret = []byte(config.ConfigLoad().SECRET_KEY)

func JWTSign(userID string, exp time.Duration, roles ...string) (string, error) {
	var role string
	if len(roles) > 0 {
		role = roles[0]
	}

	claims := CustomClaims{
		Role: role,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(exp)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
			// Issuer:    "your-app",
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	jwtToken, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return jwtToken, nil
}

func ParseToken(tokenString string) (*CustomClaims, error) {
	claims := &CustomClaims{}

	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (any, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("invalid signing method")
		}
		return jwtSecret, nil
	})

	if err != nil || !token.Valid {
		return nil, err
	}

	return claims, nil
}

func BearerAuthMonth(userId string, roles ...string) (string, error) {
	t := time.Now().AddDate(0, 1, 0)
	token, err := JWTSign(userId, time.Until(t), roles...)
	if err != nil {
		return "", err
	}

	str := strings.Join([]string{"Bearer", token}, " ")
	return str, nil
}
