package handler

import (
	"net/http"

	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type TrxHandler struct {
	uc usecase.TrxUsecase
}

func NewTrxHandler(uc usecase.TrxUsecase) *TrxHandler {
	return &TrxHandler{uc: uc}
}

// List  GET /trx?page=&limit=&search=
func (h *TrxHandler) List(c *fiber.Ctx) error {
	res, err := h.uc.List(c.UserContext(), middleware.UserID(c), c.Query("search"), pageParams(c))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Get  GET /trx/:id
func (h *TrxHandler) Get(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgGetFail)
	if !ok {
		return err
	}
	res, err := h.uc.Get(c.UserContext(), middleware.UserID(c), id)
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Create  POST /trx
func (h *TrxHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateTrxRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	id, err := h.uc.Create(c.UserContext(), middleware.UserID(c), req)
	if err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, id)
}
