package handler

import (
	"github.com/fatihrizqon/tax-control-engine/internal/adapter"
	"github.com/fatihrizqon/tax-control-engine/internal/service"
	"github.com/gofiber/fiber/v2"
)

type TaxProjectionHandler struct {
	service *service.TaxProjectionService
	adapter *adapter.ExcelTrialBalanceAdapter
}

func NewTaxProjectionHandler(
	service *service.TaxProjectionService,
	adapter *adapter.ExcelTrialBalanceAdapter,
) *TaxProjectionHandler {
	return &TaxProjectionHandler{
		service: service,
		adapter: adapter,
	}
}

func (h *TaxProjectionHandler) Upload(ctx *fiber.Ctx) error {

	fileHeader, err := ctx.FormFile("file")
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"error": "file is required",
		})
	}

	file, err := fileHeader.Open()
	if err != nil {
		return ctx.Status(500).JSON(fiber.Map{
			"error": "cannot open file",
		})
	}
	defer file.Close()

	rows, err := h.adapter.Parse(file)
	if err != nil {
		return ctx.Status(400).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	aggregate := h.service.Aggregate(rows)
	result := h.service.Project(aggregate)

	return ctx.Status(fiber.StatusCreated).JSON(fiber.Map{
		"status":  201,
		"message": "Tax projection has been generated.",
		"data":    result,
	})
}
