package handler

import (
	"EnergyProject/internal/model"
	sh "EnergyProject/internal/schemes"
	"EnergyProject/internal/service"
	"EnergyProject/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type MeasurementHandler struct {
	service *service.Service
}

func NewMeasurementHandler(s *service.Service) *MeasurementHandler {
	return &MeasurementHandler{
		service: s,
	}
}

func (h *MeasurementHandler) Create(c fiber.Ctx) error {
	logger := log.WithContext(c)
	input := &sh.CreateMeasurement{}
	if err := c.Bind().Body(input); err != nil {
		logger.Errorf("Error with parse body %v", err)
		return fiber.NewError(422, err.Error())
	}
	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}
	res, err := h.service.Measurement.Create(c.Context(), admin, input)
	if err != nil {
		return fiber.NewError(500, err.Error())
	}
	return c.JSON(res)
}

func (h *MeasurementHandler) GetAll(c fiber.Ctx) error {
	logger := log.WithContext(c)
	cursor := &sh.Cursor{}
	if err := c.Bind().Query(cursor); err != nil {
		logger.Error("Error binding request query: %v", err)
		return fiber.NewError(422, err.Error())
	}
	if cursor.Limit < 1 {
		cursor.Limit = 10
	}
	res, err := h.service.Measurement.GetAll(c.Context(), cursor)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(res)
}

func (h *MeasurementHandler) Get(c fiber.Ctx) error {
	logger := log.WithContext(c)
	mID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || mID <= 0 {
		logger.Error("Error with parse id: %v", err)
		return fiber.NewError(422, err.Error())
	}
	res, err := h.service.Measurement.Get(c.Context(), mID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(res)
}

func (h *MeasurementHandler) Update(c fiber.Ctx) error {
	input := &model.Measurement{}
	logger := log.WithContext(c)
	if err := c.Bind().Body(input); err != nil {
		logger.Errorf("Error with parse body %v", err)
		return fiber.NewError(422, err.Error())
	}
	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}
	res, err := h.service.Measurement.Update(c.Context(), admin, input)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(res)
}

func (h *MeasurementHandler) Delete(c fiber.Ctx) error {
	logger := log.WithContext(c)
	mID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil || mID <= 0 {
		logger.Error("Error with parse id: %v", err)
		return fiber.NewError(422, err.Error())
	}
	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}
	if err := h.service.Measurement.Delete(c.Context(), admin, mID); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	c.Status(204)

	return nil
}
