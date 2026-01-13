package jwtutil

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateToken(userID, role string, expiryMinutes int) (string, error) {
	claims := jwt.MapClaims{
		"sub":  userID,
		"role": role,
		"exp":  time.Now().Add(time.Duration(expiryMinutes) * time.Minute).Unix(),
		"iat":  time.Now().Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(SecretKey)
}

func ValidateToken(tokenString string) (jwt.MapClaims, error) {
	token, err := jwt.Parse(tokenString, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return SecretKey, nil
	})

	if err != nil {
		return nil, err
	}

	if !token.Valid {
		return nil, errors.New("token invalid")
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.New("invalid claims")
	}

	return claims, nil
}

func AuthorizeRole(claims jwt.MapClaims, requiredRole string) error {
	role, ok := claims["role"].(string)
	if !ok {
		return errors.New("role missing in token")
	}

	if role != requiredRole {
		return errors.New("access denied: insufficient role")
	}

	return nil
}

func PrintClaims(claims jwt.MapClaims) {
	fmt.Println("\nToken Valid ✅")
	fmt.Println("Decoded Claims:")
	fmt.Println("--------------------")
	for k, v := range claims {
		fmt.Printf("%s : %v\n", k, v)
	}
	fmt.Println("--------------------")
}
