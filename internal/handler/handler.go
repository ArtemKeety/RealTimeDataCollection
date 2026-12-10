package handler

import (
	"EnergyProject/internal/service"
	"context"
	"errors"
	"os"
	"strconv"
	"time"

	"github.com/docker/go-units"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/limiter"
	"github.com/gofiber/fiber/v3/middleware/logger"
)

type IProfileHandler interface {
	Create(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	Login(c fiber.Ctx) error
	UpdateToken(c fiber.Ctx) error
	GetCurrent(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
	LogOut(c fiber.Ctx) error
}

type ICompanyHandler interface {
	Create(c fiber.Ctx) error
	AddMember(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
}

type ITwinHandler interface {
	Create(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	Delete(c fiber.Ctx) error
}

type IMeasurementHandler interface {
	Create(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	Update(c fiber.Ctx) error
	Delete(c fiber.Ctx) error
}

type IGranularityHandler interface {
	Create(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	Update(c fiber.Ctx) error
	Delete(c fiber.Ctx) error
}

type IApiKeyHandler interface {
	Create(c fiber.Ctx) error
	GetAll(c fiber.Ctx) error
	Get(c fiber.Ctx) error
	Delete(c fiber.Ctx) error
}

type IMeasurementValueHandler interface {
	InsertMany(c fiber.Ctx) error
	InsertManyFull(c fiber.Ctx) error
	Get(c fiber.Ctx) error
}

type Handler struct {
	Profile          IProfileHandler
	Company          ICompanyHandler
	Twin             ITwinHandler
	Measurement      IMeasurementHandler
	Granularity      IGranularityHandler
	ApiKey           IApiKeyHandler
	MeasurementValue IMeasurementValueHandler
}

func NewHandler(s *service.Service) *Handler {
	return &Handler{
		Profile:          NewProfileHandler(s),
		Company:          NewCompanyHandler(s),
		Twin:             NewTwinHandler(s),
		Measurement:      NewMeasurementHandler(s),
		Granularity:      NewGranularityHandler(s),
		ApiKey:           NewApiKeyHandler(s),
		MeasurementValue: NewMeasurementValueHandler(s),
	}
}

func (h *Handler) InitRouter(m *Middleware) (*fiber.App, error) {
	timeOut, err := time.ParseDuration(os.Getenv("TIMEOUT"))
	if err != nil {
		return nil, err
	}
	limitTime, err := time.ParseDuration(os.Getenv("LIMIT_EXPIRATION"))
	if err != nil {
		return nil, err
	}
	maxLimit, err := strconv.Atoi(os.Getenv("LIMIT_MAX"))
	if err != nil {
		return nil, err
	}
	concurrency, err := strconv.Atoi(os.Getenv("MAX_CONCURRENCY"))
	if err != nil {
		return nil, err
	}
	readTimeout, err := time.ParseDuration(os.Getenv("READ_TIMEOUT"))
	if err != nil {
		return nil, err
	}
	writeTimeout, err := time.ParseDuration(os.Getenv("WRITE_TIMEOUT"))
	if err != nil {
		return nil, err
	}
	idleTimeout, err := time.ParseDuration(os.Getenv("IDLE_TIMEOUT"))
	if err != nil {
		return nil, err
	}
	bodyLimit, err := units.RAMInBytes(os.Getenv("BODY_LIMIT"))
	if err != nil {
		return nil, err
	}

	authMiddleware := m.authHandler([]byte(os.Getenv("SECRET_KEY")))
	apiKeyMiddleware := m.ApiKeyHandler()
	limitMiddleware := limiter.New(limiter.Config{
		Max:               maxLimit,
		Expiration:        limitTime,
		LimiterMiddleware: limiter.SlidingWindow{},
	})
	app := fiber.New(fiber.Config{
		Concurrency:  concurrency,
		ReadTimeout:  readTimeout,
		WriteTimeout: writeTimeout,
		IdleTimeout:  idleTimeout,
		BodyLimit:    int(bodyLimit),
		ErrorHandler: func(c fiber.Ctx, err error) error {
			switch {
			case errors.Is(err, context.DeadlineExceeded):
				return fiber.NewError(fiber.StatusGatewayTimeout, "timeout error")
			case errors.Is(err, context.Canceled):
				return fiber.NewError(409, "Client closed")
			}
			return fiber.DefaultErrorHandler(c, err)
		},
	})
	app.Use(logger.New(logger.Config{
		Format:     "${time} ${status} ${latency} ${method} ${path}\n",
		TimeFormat: "2006-01-02T15:04:05Z07:00",
		TimeZone:   "UTC",
	}))
	app.Use(limitMiddleware)
	app.Use(m.timeOut(timeOut))

	profile := app.Group("/profile")
	{
		profile.Post("/sign-up", h.Profile.Create)
		profile.Post("/sign-in", h.Profile.Login)
		profile.Post("/refresh", h.Profile.UpdateToken)
		profile.Post("/logout", h.Profile.LogOut)
		profile.Get("", authMiddleware, h.Profile.GetAll)
		profile.Get("/:id<int>", authMiddleware, h.Profile.Get)
		profile.Get("/current", authMiddleware, h.Profile.GetCurrent)
	}
	company := app.Group("/company", authMiddleware)
	{
		company.Get("", h.Company.GetAll)
		company.Post("", h.Company.Create)
		company.Get("/:id<int>", h.Company.Get)
		company.Post("/members", h.Company.AddMember)
	}
	twin := app.Group("/twin", authMiddleware)
	{
		twin.Get("", h.Twin.GetAll)
		twin.Post("", h.Twin.Create)
		twin.Get("/:id<int>", h.Twin.Get)
		twin.Delete("/:id<int>", h.Twin.Delete)
	}
	measurement := app.Group("/measurement", authMiddleware)
	{
		measurement.Get("", h.Measurement.GetAll)
		measurement.Get("/:id<int>", h.Measurement.Get)
		measurement.Post("", h.Measurement.Create)
		measurement.Put("", h.Measurement.Update)
		measurement.Delete("/:id<int>", h.Measurement.Delete)
	}
	granularity := app.Group("/granularity", authMiddleware)
	{
		granularity.Get("", h.Granularity.GetAll)
		granularity.Get("/:id<int>", h.Granularity.Get)
		granularity.Post("", h.Granularity.Create)
		granularity.Put("", h.Granularity.Update)
		granularity.Delete("/:id<int>", h.Granularity.Delete)
	}
	apiKey := app.Group("/api-key", authMiddleware)
	{
		apiKey.Get("", h.ApiKey.GetAll)
		apiKey.Post("", h.ApiKey.Create)
		apiKey.Get("/:id<int>", h.ApiKey.Get)
		apiKey.Delete("/:id<int>", h.ApiKey.Delete)
	}
	value := app.Group("/measurement-value")
	{
		value.Get("", h.MeasurementValue.Get)
		value.Post("", apiKeyMiddleware, h.MeasurementValue.InsertMany)
		value.Post("/admin", authMiddleware, h.MeasurementValue.InsertManyFull)
	}

	return app, nil
}
