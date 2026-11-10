package handler

import (
	sh "EnergyProject/internal/schemes"
	"EnergyProject/internal/service"
	"EnergyProject/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type ApiKeyHandler struct {
	service *service.Service
}

func NewApiKeyHandler(s *service.Service) *ApiKeyHandler {
	return &ApiKeyHandler{
		service: s,
	}
}

func (h *ApiKeyHandler) Create(c fiber.Ctx) error {
	logger := log.WithContext(c)
	input := &sh.CreateApiKey{}
	if err := c.Bind().Body(input); err != nil {
		logger.Error("Error binding request body: %v", err)
		return fiber.NewError(422, err.Error())
	}

	profileID, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}

	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}

	twin, err := h.service.ApiKey.Create(c.Context(), input, profileID, admin)
	if err != nil {
		logger.Errorf("error with create twin %v", err)
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(twin)
}

func (h *ApiKeyHandler) GetAll(c fiber.Ctx) error {
	logger := log.WithContext(c)
	cursor := &sh.Cursor{}
	if err := c.Bind().Query(cursor); err != nil {
		logger.Error("Error binding request query: %v", err)
		return fiber.NewError(422, err.Error())
	}

	if cursor.Limit < 1 {
		cursor.Limit = 10
	}

	profileID, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}

	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}

	company, err := h.service.ApiKey.GetAll(c.Context(), profileID, admin, cursor)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(company)
}

func (h *ApiKeyHandler) Get(c fiber.Ctx) error {
	logger := log.WithContext(c)
	ID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || ID <= 0 {
		logger.Error("Error with parse Twin id: %v", err)
		return fiber.NewError(422, err.Error())
	}

	profileID, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}

	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}

	res, err := h.service.ApiKey.Get(c.Context(), profileID, ID, admin)
	if err != nil {
		logger.Error("Error with find profile id: %v", err)
		return fiber.NewError(404, err.Error())
	}

	return c.JSON(res)
}

func (h *ApiKeyHandler) Delete(c fiber.Ctx) error {
	logger := log.WithContext(c)
	ID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || ID <= 0 {
		logger.Error("Error with parse Twin id: %v", err)
		return fiber.NewError(422, err.Error())
	}

	profileID, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}

	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}

	err = h.service.ApiKey.Delete(c.Context(), profileID, ID, admin)
	if err != nil {
		logger.Error("Error with find profile id: %v", err)
		return fiber.NewError(404, err.Error())
	}
	c.Status(204)

	return nil
}
