package service

import (
	"EnergyProject/internal/model"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrTokenExpired          = errors.New("token expired")
	ErrTokenMalformed        = errors.New("token malformed")
	ErrTokenSignatureInvalid = errors.New("token signature invalid")
	ErrTokenInvalid          = errors.New("Not valid token")
	AccessToken              = "access"
	RefreshToken             = "refresh"
)

func hashPassword(password string) (string, error) {
	byte_password := []byte(password)

	hashedPassword, err := bcrypt.GenerateFromPassword(byte_password, bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}

	return string(hashedPassword), nil
}

func checkPasswordHash(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

func generateToken(user *model.Profile, times time.Duration, code string) (string, error) {
	claims := jwt.MapClaims{
		"id":    user.ID,
		"admin": user.Admin,
		"exp":   time.Now().Add(times).Unix(),
		"kind":  code,
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(os.Getenv("SECRET_KEY")))
	if err != nil {
		return "", err
	}
	return t, nil
}

func ParseToken(tokenString string) (*model.Profile, error) {
	token, err := jwt.Parse(
		tokenString,
		func(token *jwt.Token) (any, error) {
			return []byte(os.Getenv("SECRET_KEY")), nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
	)

	if err != nil {
		switch {
		case errors.Is(err, jwt.ErrTokenExpired):
			return nil, ErrTokenExpired
		case errors.Is(err, jwt.ErrTokenMalformed):
			return nil, ErrTokenMalformed
		case errors.Is(err, jwt.ErrTokenSignatureInvalid):
			return nil, ErrTokenSignatureInvalid
		}
		return nil, err
	}

	if !token.Valid {
		return nil, ErrTokenInvalid
	}

	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, ErrTokenInvalid
	}

	idF, ok := claims["id"].(float64)
	if !ok {
		return nil, ErrTokenInvalid
	}

	admin, ok := claims["admin"].(bool)
	if !ok {
		return nil, ErrTokenInvalid
	}

	profile := &model.Profile{
		ID:    int64(idF),
		Admin: admin,
	}

	return profile, nil
}
