package handler

import (
	"net/http"

	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type TokoHandler struct {
	uc usecase.TokoUsecase
}

func NewTokoHandler(uc usecase.TokoUsecase) *TokoHandler {
	return &TokoHandler{uc: uc}
}

// GetMine  GET /toko/my
func (h *TokoHandler) GetMine(c *fiber.Ctx) error {
	res, err := h.uc.GetMine(c.UserContext(), middleware.UserID(c))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// List  GET /toko?page=&limit=&nama=
func (h *TokoHandler) List(c *fiber.Ctx) error {
	res, err := h.uc.List(c.UserContext(), c.Query("nama"), pageParams(c))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Get  GET /toko/:id_toko
func (h *TokoHandler) Get(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id_toko", msgGetFail)
	if !ok {
		return err
	}
	res, err := h.uc.Get(c.UserContext(), id)
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Update  PUT /toko/:id_toko  (form-data: nama_toko, photo)
func (h *TokoHandler) Update(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id_toko", msgUpdateFail)
	if !ok {
		return err
	}
	var req dto.UpdateTokoRequest
	if ok, err := bindJSON(c, &req, msgUpdateFail); !ok {
		return err
	}
	req.Photo = optionalFile(c, "photo")

	res, err := h.uc.Update(c.UserContext(), middleware.UserID(c), id, req)
	if err != nil {
		return response.FromError(c, msgUpdateFail, err)
	}
	return response.Success(c, http.StatusOK, msgUpdateOK, res)
}
