package root

import (
	"github.com/example/fiber-go-microservice-boilerplate/internal/config"
	"github.com/gofiber/fiber/v2"
)

type Handler struct {
	cfg config.Config
}

func NewHandler(cfg config.Config) *Handler {
	return &Handler{cfg: cfg}
}

func (h *Handler) Get(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"ok":      true,
		"service": h.cfg.ServiceName,
		"message": "Go microservice is running",
		"endpoints": fiber.Map{
			"health": "/api/v1/health",
			"ready":  "/api/v1/ready",
			"items":  "/api/v1/items",
		},
	})
}
