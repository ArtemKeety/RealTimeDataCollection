package service

import (
	"EnergyProject/internal/model"
	"errors"
	"fmt"
	"os"
	"time"

	jwt "github.com/golang-jwt/jwt"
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

	hashedPasswordStr := string(hashedPassword)

	return hashedPasswordStr, err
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
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(os.Getenv("SECRET_KEY")), nil
	})

	if err != nil {
		var ve *jwt.ValidationError
		if errors.As(err, &ve) {
			if ve.Errors&jwt.ValidationErrorExpired != 0 {
				return nil, ErrTokenExpired
			}
			if ve.Errors&jwt.ValidationErrorMalformed != 0 {
				return nil, ErrTokenMalformed
			}
			if ve.Errors&jwt.ValidationErrorSignatureInvalid != 0 {
				return nil, ErrTokenSignatureInvalid
			}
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

	user := &model.Profile{
		ID:    int64(idF),
		Admin: admin,
	}

	return user, nil
}
