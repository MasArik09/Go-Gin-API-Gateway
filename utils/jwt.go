package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Gunakan secret key standar untuk development
var jwtSecret = []byte("rahasia-gateway")

// Claims merepresentasikan payload yang akan disimpan di dalam token JWT
type Claims struct {
	Username string `json:"username"`
	jwt.RegisteredClaims
}

// GenerateToken membuat token JWT baru berdasarkan username dengan masa berlaku 15 menit
func GenerateToken(username string) (string, error) {
	// Masa berlaku token diset ke 15 menit dari sekarang
	expirationTime := time.Now().Add(15 * time.Minute)

	claims := &Claims{
		Username: username,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	// Buat token dengan algoritma signing HS256
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	// Tandatangani token dengan secret key
	tokenString, err := token.SignedString(jwtSecret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken memverifikasi token dan mengembalikan object Claims jika valid
func ValidateToken(tokenString string) (*Claims, error) {
	claims := &Claims{}

	// Parse token dan validasi metode signing serta secret key
	token, err := jwt.ParseWithClaims(tokenString, claims, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return jwtSecret, nil
	})

	if err != nil {
		return nil, err
	}

	// Cek apakah token tersebut valid
	if !token.Valid {
		return nil, errors.New("invalid token")
	}

	return claims, nil
}
