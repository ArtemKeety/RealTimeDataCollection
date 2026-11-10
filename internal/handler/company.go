package handler

import (
	sh "EnergyProject/internal/schemes"
	"EnergyProject/internal/service"
	"EnergyProject/utils"
	"strconv"

	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/log"
)

type CompanyHandler struct {
	service *service.Service
}

func NewCompanyHandler(s *service.Service) *CompanyHandler {
	return &CompanyHandler{
		service: s,
	}
}

func (h *CompanyHandler) Create(c fiber.Ctx) error {
	var input *sh.CreateCompany = new(sh.CreateCompany)
	if err := c.Bind().Body(input); err != nil {
		return fiber.NewError(422, "not valid data")
	}
	id, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}
	company, err := h.service.Company.Create(c.Context(), id, input)
	if err != nil {
		return fiber.NewError(500, err.Error())
	}
	return c.JSON(company)
}

func (h *CompanyHandler) AddMember(c fiber.Ctx) error {
	var input *sh.IncludeInCompany = new(sh.IncludeInCompany)
	if err := c.Bind().Body(input); err != nil {
		return fiber.NewError(422, "not valid data")
	}

	profileID, ok := c.Locals(utils.UserID).(int64)
	if !ok {
		return fiber.NewError(400, "Not profile_id")
	}

	admin, ok := c.Locals(utils.IsAdmin).(bool)
	if !ok {
		admin = false
	}

	if err := h.service.Company.AddMember(c.Context(), admin, profileID, input); err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.SendStatus(fiber.StatusNoContent)
}

func (h *CompanyHandler) Get(c fiber.Ctx) error {
	logger := log.WithContext(c)
	companyID, err := strconv.ParseInt(c.Params("id"), 10, 64)
	if err != nil {
		logger.Error("Error with parse profile id: %v", err)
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

	company, err := h.service.Company.Get(c.Context(), companyID, admin, profileID)
	if err != nil {
		logger.Error("Error with find profile id: %v", err)
		return fiber.NewError(404, err.Error())
	}

	return c.JSON(company)
}

func (h *CompanyHandler) GetAll(c fiber.Ctx) error {
	logger := log.WithContext(c)
	var cursor *sh.Cursor = new(sh.Cursor)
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

	company, err := h.service.Company.GetAll(c.Context(), cursor, admin, profileID)
	if err != nil {
		return fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return c.JSON(company)
}
