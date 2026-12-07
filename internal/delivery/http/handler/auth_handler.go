package handler

import (
	"net/http"

	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	uc usecase.AuthUsecase
}

func NewAuthHandler(uc usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{uc: uc}
}

// Register  POST /auth/register
func (h *AuthHandler) Register(c *fiber.Ctx) error {
	var req dto.RegisterRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	if err := h.uc.Register(c.UserContext(), req); err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, "Register Succeed")
}

// Login  POST /auth/login
func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req dto.LoginRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	res, err := h.uc.Login(c.UserContext(), req)
	if err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, res)
}
