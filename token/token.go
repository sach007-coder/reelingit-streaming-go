// Package token creates and checks the signed JWTs that keep users logged in.
package token

import (
	"strconv"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const lifetime = 72 * time.Hour

func Create(secret []byte, userID int) (string, error) {
	now := time.Now()
	return jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.RegisteredClaims{
		Subject:   strconv.Itoa(userID),
		IssuedAt:  jwt.NewNumericDate(now),
		ExpiresAt: jwt.NewNumericDate(now.Add(lifetime)),
	}).SignedString(secret)
}

// Validate returns the user ID from a token that we signed and that has not expired.
func Validate(secret []byte, tokenString string) (int, error) {
	var claims jwt.RegisteredClaims
	_, err := jwt.ParseWithClaims(tokenString, &claims,
		func(*jwt.Token) (any, error) { return secret, nil },
		// Fixing the algorithm stops an attacker from choosing "none".
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return 0, err
	}
	return strconv.Atoi(claims.Subject)
}
