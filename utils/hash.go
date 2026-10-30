package utils

import (
	"EnergyProject/internal/model"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

const (
	UserID  = "id"
	IsAdmin = "admin"
	EXP     = "exp"
	TwinID  = "twinID"
)

func GetHashPassword(s string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func SimpleHash(s string) string {
	new := sha256.Sum256([]byte(s))
	return hex.EncodeToString(new[:])
}

func GenerateUniqueString(length int) (string, error) {
	random := make([]byte, (length+1)/2)
	if _, err := rand.Read(random); err != nil {
		return "", err
	}
	return hex.EncodeToString(random)[:length], nil
}

func CheckHash(s, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(s))
	return err == nil
}

func GenerateToken(user *model.Profile, times time.Duration, secret string) (string, error) {
	claims := jwt.MapClaims{
		UserID:  user.ID,
		IsAdmin: user.Admin,
		EXP:     time.Now().Add(times).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}
	return t, nil
}
