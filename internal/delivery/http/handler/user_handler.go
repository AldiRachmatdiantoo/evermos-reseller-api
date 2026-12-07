package handler

import (
	"net/http"

	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	uc usecase.UserUsecase
}

func NewUserHandler(uc usecase.UserUsecase) *UserHandler {
	return &UserHandler{uc: uc}
}

// GetProfile  GET /user
func (h *UserHandler) GetProfile(c *fiber.Ctx) error {
	res, err := h.uc.GetProfile(c.UserContext(), middleware.UserID(c))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// UpdateProfile  PUT /user
func (h *UserHandler) UpdateProfile(c *fiber.Ctx) error {
	var req dto.UpdateProfileRequest
	if ok, err := bindJSON(c, &req, msgUpdateFail); !ok {
		return err
	}
	res, err := h.uc.UpdateProfile(c.UserContext(), middleware.UserID(c), req)
	if err != nil {
		return response.FromError(c, msgUpdateFail, err)
	}
	return response.Success(c, http.StatusOK, msgUpdateOK, res)
}
