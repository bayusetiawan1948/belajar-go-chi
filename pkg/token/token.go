package token

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

var ACCESS_SECRET = []byte("ACCESS_SECRET_KEY")
var REFRESH_SECRET = []byte("REFRESH_SECRET_KEY")

func GenerateAccessToken(userID int) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": userID,
			"exp": time.Now().Add(15 * time.Minute).Unix(),
		},
	).SignedString(ACCESS_SECRET)
}

func GenerateRefreshToken(userID int) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256,
		jwt.MapClaims{
			"sub": userID,
			"exp": time.Now().Add(7 * 24 * time.Hour).Unix(),
		},
	).SignedString(REFRESH_SECRET)
}
