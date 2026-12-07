package handler

import (
	"net/http"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
)

// ProvCityHandler meneruskan data wilayah dari API emsifa. Tidak ada logika
// bisnis di sini, jadi handler langsung memakai WilayahService.
type ProvCityHandler struct {
	wilayah domain.WilayahService
}

func NewProvCityHandler(w domain.WilayahService) *ProvCityHandler {
	return &ProvCityHandler{wilayah: w}
}

// ListProvinces  GET /provcity/listprovincies
func (h *ProvCityHandler) ListProvinces(c *fiber.Ctx) error {
	res, err := h.wilayah.ListProvinces(c.UserContext())
	return h.reply(c, res, err)
}

// ListCities  GET /provcity/listcities/:prov_id
func (h *ProvCityHandler) ListCities(c *fiber.Ctx) error {
	res, err := h.wilayah.ListCities(c.UserContext(), c.Params("prov_id"))
	return h.reply(c, res, err)
}

// DetailProvince  GET /provcity/detailprovince/:prov_id
func (h *ProvCityHandler) DetailProvince(c *fiber.Ctx) error {
	res, err := h.wilayah.GetProvince(c.UserContext(), c.Params("prov_id"))
	return h.reply(c, res, err)
}

// DetailCity  GET /provcity/detailcity/:city_id
func (h *ProvCityHandler) DetailCity(c *fiber.Ctx) error {
	res, err := h.wilayah.GetCity(c.UserContext(), c.Params("city_id"))
	return h.reply(c, res, err)
}

func (h *ProvCityHandler) reply(c *fiber.Ctx, data any, err error) error {
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, data)
}
