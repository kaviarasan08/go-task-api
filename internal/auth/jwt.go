package auth

import (
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {
	UserID int64 `json:"user_id"`
	jwt.RegisteredClaims
}

func GenerateToken(userId int64) (string, error) {

	// jwt -> heaer algm and typ()jwt, payload(user info adn expiry time), signature (secret key)

	secret := os.Getenv("JWT_SECRET")

	if secret == ""{
		return "", errors.New("JWT is not configured")
	}

	claims := Claims {
		UserID: userId,
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer: "go_task_api",
			IssuedAt: jwt.NewNumericDate(time.Now()),
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte(secret))

	if err!= nil {
		return "", fmt.Errorf("Sign jwt : %w", err)
	}

	return signedToken, nil

}

func ValidateToken(tokenString string) (*Claims, error) {
    secret := os.Getenv("JWT_SECRET")
    if secret == "" {
        return nil, errors.New("JWT_SECRET is not configured")
    }

    token, err := jwt.ParseWithClaims(
        tokenString, // token
        &Claims{}, // it will store data in the claims after validating
        func(token *jwt.Token) (interface{}, error) {
            if token.Method != jwt.SigningMethodHS256 {
                return nil, errors.New("unexpected signing method")
            }

            return []byte(secret), nil
        },
        jwt.WithIssuer("go_task_api"),
    )

    if err != nil {
        return nil, err
    }

    claims, ok := token.Claims.(*Claims) // checking whether the stored claims is our claims struct (checking teh type)
    if !ok || !token.Valid {
        return nil, errors.New("invalid token")
    }

    if claims.UserID <= 0 {
		fmt.Println(claims.UserID)
        return nil, errors.New("invalid user ID in token")

    }

    return claims, nil
}
