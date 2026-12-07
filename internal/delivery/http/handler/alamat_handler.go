package handler

import (
	"net/http"

	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type AlamatHandler struct {
	uc usecase.AlamatUsecase
}

func NewAlamatHandler(uc usecase.AlamatUsecase) *AlamatHandler {
	return &AlamatHandler{uc: uc}
}

// List  GET /user/alamat?judul_alamat=
func (h *AlamatHandler) List(c *fiber.Ctx) error {
	res, err := h.uc.List(c.UserContext(), middleware.UserID(c), c.Query("judul_alamat"))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Get  GET /user/alamat/:id
func (h *AlamatHandler) Get(c *fiber.Ctx) error {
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

// Create  POST /user/alamat
func (h *AlamatHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateAlamatRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	id, err := h.uc.Create(c.UserContext(), middleware.UserID(c), req)
	if err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, id)
}

// Update  PUT /user/alamat/:id
func (h *AlamatHandler) Update(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgUpdateFail)
	if !ok {
		return err
	}
	var req dto.UpdateAlamatRequest
	if ok, err := bindJSON(c, &req, msgUpdateFail); !ok {
		return err
	}
	res, err := h.uc.Update(c.UserContext(), middleware.UserID(c), id, req)
	if err != nil {
		return response.FromError(c, msgUpdateFail, err)
	}
	return response.Success(c, http.StatusOK, msgUpdateOK, res)
}

// Delete  DELETE /user/alamat/:id
func (h *AlamatHandler) Delete(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgDeleteFail)
	if !ok {
		return err
	}
	if err := h.uc.Delete(c.UserContext(), middleware.UserID(c), id); err != nil {
		return response.FromError(c, msgDeleteFail, err)
	}
	return response.Success(c, http.StatusOK, msgDeleteOK, "")
}
