package response

import (
	"log"
	"net/http"

	"evermos-mini/internal/pkg/apperror"

	"github.com/gofiber/fiber/v2"
)

// Body mengikuti format Postman collection: {status, message, errors, data}.
type Body struct {
	Status  bool     `json:"status"`
	Message string   `json:"message"`
	Errors  []string `json:"errors"`
	Data    any      `json:"data"`
}

func Success(c *fiber.Ctx, code int, message string, data any) error {
	return c.Status(code).JSON(Body{Status: true, Message: message, Errors: nil, Data: data})
}

func Fail(c *fiber.Ctx, code int, message string, errs ...string) error {
	if len(errs) == 0 {
		errs = []string{http.StatusText(code)}
	}
	return c.Status(code).JSON(Body{Status: false, Message: message, Errors: errs, Data: nil})
}

// FromError mengubah error dari usecase menjadi response. Error tak terduga
// dicatat di log dan tidak dibocorkan ke client.
func FromError(c *fiber.Ctx, message string, err error) error {
	code := apperror.StatusOf(err)
	if code == http.StatusInternalServerError {
		log.Printf("[ERROR] %s %s: %v", c.Method(), c.Path(), err)
		return Fail(c, code, message, "terjadi kesalahan pada server")
	}
	return Fail(c, code, message, err.Error())
}
