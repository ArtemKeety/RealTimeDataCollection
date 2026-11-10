package handler

import (
	sh "EnergyProject/internal/schemes"
	"EnergyProject/internal/service"
	"EnergyProject/utils"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type MeasurementValueHandler struct {
	service *service.Service
}

func NewMeasurementValueHandler(s *service.Service) *MeasurementValueHandler {
	return &MeasurementValueHandler{
		service: s,
	}
}

func (h *MeasurementValueHandler) InsertMany(c fiber.Ctx) error {
	logger := log.WithContext(c)
	id, ok := c.Locals(utils.TwinID).(int64)
	if !ok {
		return fiber.NewError(400, "Not twin id")
	}
	var values []sh.MeasurementValue
	if err := c.Bind().Body(&values); err != nil {
		logger.Error("Error binding request query: %v", err)
		return fiber.NewError(422, err.Error())
	}
	if len(values) == 0 {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "empty values")
	}
	err := h.service.MeasurementValue.InsertMany(c.Context(), id, values)
	if err != nil {
		logger.Error("Error in insert values: %v", err)
		return fiber.NewError(500, err.Error())
	}
	return c.SendStatus(fiber.StatusCreated)
}

func (h *MeasurementValueHandler) InsertManyFull(c fiber.Ctx) error {
	logger := log.WithContext(c)
	admin, _ := c.Locals(utils.IsAdmin).(bool)

	var values []sh.MeasurementValueFull
	if err := c.Bind().Body(&values); err != nil {
		logger.Error("Error binding request query: %v", err)
		return fiber.NewError(422, err.Error())
	}
	if len(values) == 0 {
		return fiber.NewError(fiber.StatusUnprocessableEntity, "empty values")
	}

	err := h.service.MeasurementValue.InsertManyFull(c.Context(), admin, values)
	if err != nil {
		logger.Error("Error in insert values: %v", err)
		return fiber.NewError(500, err.Error())
	}
	return c.SendStatus(fiber.StatusCreated)
}

func (h *MeasurementValueHandler) Get(c fiber.Ctx) error {
	logger := log.WithContext(c)
	filter := &sh.FindMeasurementValue{}
	if err := c.Bind().Query(filter); err != nil {
		logger.Error("Error binding request query: %v", err)
		return fiber.NewError(422, err.Error())
	}
	values, err := h.service.MeasurementValue.Get(c.Context(), filter)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}
	return c.JSON(values)
}
