package controllers

import (
	"errors"
	"go-gin-api-gateway/config"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User represents the user model in the database
type User struct {
	gorm.Model
	Username string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

// RegisterUser hashes the password and saves a new user to the database
func RegisterUser(username, password string) (*User, error) {
	// Cek apakah username sudah ada
	var existingUser User
	if err := config.DB.Where("username = ?", username).First(&existingUser).Error; err == nil {
		return nil, errors.New("username already exists")
	}

	// Hash password menggunakan bcrypt
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Buat user baru
	user := User{
		Username: username,
		Password: string(hashedPassword),
	}

	// Simpan ke database
	if err := config.DB.Create(&user).Error; err != nil {
		return nil, err
	}

	return &user, nil
}

// LoginUser verifies the username and password during login
func LoginUser(username, password string) (*User, error) {
	var user User

	// Cari user berdasarkan username
	if err := config.DB.Where("username = ?", username).First(&user).Error; err != nil {
		return nil, errors.New("invalid username or password")
	}

	// Verifikasi kecocokan password yang diberikan dengan hash di database
	err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, errors.New("invalid username or password")
	}

	return &user, nil
}
