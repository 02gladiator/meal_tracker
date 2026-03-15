package utils

import (
	"github.com/golang-jwt/jwt/v5"
)

func ParseToken(tokenString string, secret string) (int64, error) {

	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	})

	if err != nil {
		return 0, err
	}

	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {

		userID := int64(claims["user_id"].(float64))

		return userID, nil
	}

	return 0, err
}
