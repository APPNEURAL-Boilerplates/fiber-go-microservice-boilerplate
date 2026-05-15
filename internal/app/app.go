package app

import (
	"io"
	"log/slog"

	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/example/fiber-go-microservice-boilerplate/internal/common"
	"github.com/example/fiber-go-microservice-boilerplate/internal/config"
	"github.com/example/fiber-go-microservice-boilerplate/internal/modules/health"
	"github.com/example/fiber-go-microservice-boilerplate/internal/modules/items"
	"github.com/example/fiber-go-microservice-boilerplate/internal/modules/root"
)

func NewRouter(cfg config.Config, logger *slog.Logger) *fiber.App {
	if logger == nil {
		logger = slog.New(slog.NewJSONHandler(io.Discard, nil))
	}

	app := fiber.New(fiber.Config{
		AppName:      cfg.ServiceName,
		ReadTimeout:  10,
		WriteTimeout: 10,
		IdleTimeout:  60,
		ErrorHandler: func(c *fiber.Ctx, err error) error {
			return common.ErrorResponseJSON(c, err)
		},
	})

	app.Use(recover.New())

	rootHandler := root.NewHandler(cfg)
	healthHandler := health.NewHandler(cfg)

	itemRepository := items.NewMemoryRepository()
	itemService := items.NewService(itemRepository)
	itemHandler := items.NewHandler(itemService)

	app.Get("/", rootHandler.Get)

	v1 := app.Group("/api/v1")
	v1.Get("/health", healthHandler.Health)
	v1.Get("/ready", healthHandler.Ready)

	itemsGroup := v1.Group("/items")
	itemsGroup.Get("", itemHandler.List)
	itemsGroup.Post("", itemHandler.Create)
	itemsGroup.Get("/:id", itemHandler.Get)

	app.Use(func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"ok": false,
			"error": fiber.Map{
				"code":    "NOT_FOUND",
				"message": "Route not found",
			},
		})
	})

	return app
}
