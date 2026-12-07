package handler

import (
	"net/http"

	"evermos-mini/internal/delivery/http/middleware"
	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type ProdukHandler struct {
	uc usecase.ProdukUsecase
}

func NewProdukHandler(uc usecase.ProdukUsecase) *ProdukHandler {
	return &ProdukHandler{uc: uc}
}

// List  GET /product?page=&limit=&nama_produk=&category_id=&toko_id=&min_harga=&max_harga=
func (h *ProdukHandler) List(c *fiber.Ctx) error {
	f := domain.ProdukFilter{
		Nama:       c.Query("nama_produk"),
		CategoryID: uint(max(c.QueryInt("category_id"), 0)),
		TokoID:     uint(max(c.QueryInt("toko_id"), 0)),
		MinHarga:   c.QueryInt("min_harga"),
		MaxHarga:   c.QueryInt("max_harga"),
	}
	res, err := h.uc.List(c.UserContext(), f, pageParams(c))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Get  GET /product/:id
func (h *ProdukHandler) Get(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgGetFail)
	if !ok {
		return err
	}
	res, err := h.uc.Get(c.UserContext(), id)
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Create  POST /product  (form-data, file di field "photos")
func (h *ProdukHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateProdukRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	req.Photos = formFiles(c, "photos")

	id, err := h.uc.Create(c.UserContext(), middleware.UserID(c), req)
	if err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, id)
}

// Update  PUT /product/:id  (form-data)
func (h *ProdukHandler) Update(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgUpdateFail)
	if !ok {
		return err
	}
	var req dto.UpdateProdukRequest
	if ok, err := bindJSON(c, &req, msgUpdateFail); !ok {
		return err
	}
	req.Photos = formFiles(c, "photos")

	res, err := h.uc.Update(c.UserContext(), middleware.UserID(c), id, req)
	if err != nil {
		return response.FromError(c, msgUpdateFail, err)
	}
	return response.Success(c, http.StatusOK, msgUpdateOK, res)
}

// Delete  DELETE /product/:id
func (h *ProdukHandler) Delete(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgDeleteFail)
	if !ok {
		return err
	}
	if err := h.uc.Delete(c.UserContext(), middleware.UserID(c), id); err != nil {
		return response.FromError(c, msgDeleteFail, err)
	}
	return response.Success(c, http.StatusOK, msgDeleteOK, "")
}
