package handler

import (
	"EnergyProject/internal/service"
	"EnergyProject/utils"
	"context"
	"time"

	jwtWare "github.com/gofiber/contrib/v3/jwt"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/keyauth"
	"github.com/golang-jwt/jwt/v5"
)

type Middleware struct {
	service *service.Service
}

func NewMiddleware(s *service.Service) *Middleware {
	return &Middleware{
		service: s,
	}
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
			c.Locals(utils.UserID, int64(claims[utils.UserID].(float64)))
			c.Locals(utils.IsAdmin, claims[utils.IsAdmin].(bool))
			return c.Next()
		},
	})
	return auth
}

func (s *Middleware) ApiKeyHandler() fiber.Handler {
	auth := keyauth.New(keyauth.Config{
		Validator: func(c fiber.Ctx, key string) (bool, error) {
			id, err := s.service.ApiKey.Valid(c.Context(), key)
			if err != nil {
				return false, fiber.NewError(500, err.Error())
			}
			if id < 1 {
				return false, fiber.NewError(401, "no access")
			}
			c.Locals(utils.TwinID, id)
			return true, nil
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
