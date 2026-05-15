package common

import "github.com/gofiber/fiber/v2"

type SuccessResponse struct {
	OK   bool `json:"ok"`
	Data any  `json:"data,omitempty"`
}

type ErrorPayload struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type ErrorResponse struct {
	OK    bool         `json:"ok"`
	Error ErrorPayload `json:"error"`
}

func JSON(c *fiber.Ctx, status int, data any) error {
	return c.Status(status).JSON(SuccessResponse{OK: true, Data: data})
}

func ErrorResponseJSON(c *fiber.Ctx, err error) error {
	appError := ToAppError(err)
	return c.Status(appError.Status).JSON(ErrorResponse{
		OK: false,
		Error: ErrorPayload{
			Code:    appError.Code,
			Message: appError.Message,
		},
	})
}
