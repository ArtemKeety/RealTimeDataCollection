package handler

import (
	sh "EnergyProject/internal/schemes"
	"EnergyProject/internal/service"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type ProfileHandler struct {
	service *service.Service
}

func NewProfileHandler(s *service.Service) *ProfileHandler {
	return &ProfileHandler{service: s}
}

func (h *ProfileHandler) Create(c fiber.Ctx) error {
	logger := log.WithContext(c)
	var profile *sh.CreateProfile = new(sh.CreateProfile)
	if err := c.Bind().Body(profile); err != nil {
		logger.Error("Error binding request body: %v", err)
		return fiber.NewError(422, err.Error())
	}
	user, err := h.service.Profile.Create(c.Context(), profile)
	if err != nil {
		logger.Error("Error with insert profile: %v", err)
		return fiber.NewError(409, err.Error())
	}

	token, err := h.service.Profile.CreateTokens(user)
	if err != nil {
		logger.Error("Error with create token: %v", err)
		return fiber.NewError(500, err.Error())
	}

	return c.JSON(token)
}

func (h *ProfileHandler) Get(c fiber.Ctx) error {
	logger := log.WithContext(c)
	id, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		logger.Error("Error with parse profile id: %v", err)
		return fiber.NewError(422, err.Error())
	}

	user, err := h.service.Profile.Get(c.Context(), id)
	if err != nil {
		logger.Error("Error with find profile id: %v", err)
		return fiber.NewError(404, err.Error())
	}

	return c.JSON(user)
}

func (h *ProfileHandler) GetCurrent(c fiber.Ctx) error {
	logger := log.WithContext(c)
	id, ok := c.Locals(userID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile id")
	}

	user, err := h.service.Profile.Get(c.Context(), id)
	if err != nil {
		logger.Error("Error with find profile id: %v", err)
		return fiber.NewError(404, err.Error())
	}

	return c.JSON(user)
}

func (h *ProfileHandler) Login(c fiber.Ctx) error {
	logger := log.WithContext(c)
	var profile sh.CreateProfile
	if err := c.Bind().Body(&profile); err != nil {
		logger.Error("Error binding request body: %v", err)
		return fiber.NewError(422, err.Error())
	}

	user, err := h.service.Profile.Exist(c.Context(), &profile)
	if err != nil {
		logger.Error("Error with find profile: %v", err)
		return fiber.NewError(409, err.Error())
	}

	token, err := h.service.Profile.CreateTokens(user)
	if err != nil {
		logger.Error("Error with create token: %v", err)
		return fiber.NewError(500, err.Error())
	}

	return c.JSON(token)
}

func (h *ProfileHandler) UpdateToken(c fiber.Ctx) error {
	logger := log.WithContext(c)
	var old_tokens *sh.Tokens = new(sh.Tokens)
	if err := c.Bind().Body(old_tokens); err != nil {
		logger.Error("Error binding request body: %v", err)
		return fiber.NewError(422, err.Error())
	}
	user, err := h.service.Profile.UpdateTokens(old_tokens)
	if err != nil {
		return fiber.NewError(400, err.Error())
	}

	new_tokens, err := h.service.Profile.CreateTokens(user)
	if err != nil {
		logger.Error("Error with create token: %v", err)
		return fiber.NewError(500, err.Error())
	}

	return c.JSON(new_tokens)
}

func (h *ProfileHandler) GetAll(c fiber.Ctx) error {
	logger := log.WithContext(c)
	var cursor *sh.Cursor = new(sh.Cursor)
	if err := c.Bind().Query(cursor); err != nil {
		logger.Error("Error binding request body: %v", err)
		return fiber.NewError(422, err.Error())
	}

	if cursor.Limit < 1 {
		cursor.Limit = 10
	}

	profiles, err := h.service.Profile.GetAll(c.Context(), cursor)
	if err != nil {
		return fiber.NewError(500, err.Error())
	}

	return c.JSON(profiles)
}
