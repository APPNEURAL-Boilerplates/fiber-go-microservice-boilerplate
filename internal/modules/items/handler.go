package items

import (
	"github.com/example/fiber-go-microservice-boilerplate/internal/common"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{service: service}
}

func (h *Handler) List(c *fiber.Ctx) error {
	items, err := h.service.List(c.Context())
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, fiber.StatusOK, fiber.Map{"items": items})
}

func (h *Handler) Get(c *fiber.Ctx) error {
	item, err := h.service.Get(c.Context(), c.Params("id"))
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, fiber.StatusOK, fiber.Map{"item": item})
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var request CreateItemRequest
	if err := c.BodyParser(&request); err != nil {
		return common.ErrorResponseJSON(c, common.Validation("invalid request body", err))
	}
	item, err := h.service.Create(c.Context(), request)
	if err != nil {
		return common.ErrorResponseJSON(c, err)
	}
	return common.JSON(c, fiber.StatusCreated, fiber.Map{"item": item})
}
