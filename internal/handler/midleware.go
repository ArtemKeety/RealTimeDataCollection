package handler

import (
	"EnergyProject/internal/service"
	"EnergyProject/utils"
	"context"
	"time"

	jwtWare "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/golang-jwt/jwt/v5"
)

const (
	authHeader = "Authorization"
	userID     = "user_id"
	isAdmin    = "admin"
)

type Middleware struct {
}

func NewMiddleware() *Middleware {
	return &Middleware{}
}

func (Middleware) timeOut(d time.Duration) fiber.Handler {
	return func(c fiber.Ctx) error {
		ctx, cancel := context.WithTimeout(c.Context(), d)
		defer cancel()
		c.SetContext(ctx)
		return c.Next()
	}
}

func (Middleware) authHandler(secretKey []byte) fiber.Handler {
	auth := jwtWare.New(jwtWare.Config{
		SigningKey: jwtWare.SigningKey{
			JWTAlg: jwtWare.HS256,
			Key:    secretKey,
		},
		SuccessHandler: func(c fiber.Ctx) error {
			claims := jwtWare.FromContext(c).Claims.(jwt.MapClaims)
			if claims["kind"] != service.AccessToken {
				return fiber.NewError(fiber.StatusUnauthorized, "access token required")
			}
			c.Locals(userID, int64(claims["id"].(float64)))
			c.Locals(isAdmin, claims["admin"].(bool))
			return c.Next()
		},
	})
	return auth
}

func (Middleware) Semaphore(size int64, d time.Duration) fiber.Handler {
	sem := utils.NewSemaphore(size)
	return func(c fiber.Ctx) error {
		if !sem.Acquire(d) {
			return fiber.NewError(fiber.StatusServiceUnavailable, "server busy, retry later")
		}
		defer sem.Release()
		return c.Next()
	}
}
