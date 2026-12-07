package handler

import (
	"net/http"

	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/response"
	"evermos-mini/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type CategoryHandler struct {
	uc usecase.CategoryUsecase
}

func NewCategoryHandler(uc usecase.CategoryUsecase) *CategoryHandler {
	return &CategoryHandler{uc: uc}
}

// List  GET /category?search=
func (h *CategoryHandler) List(c *fiber.Ctx) error {
	res, err := h.uc.List(c.UserContext(), c.Query("search"))
	if err != nil {
		return response.FromError(c, msgGetFail, err)
	}
	return response.Success(c, http.StatusOK, msgGetOK, res)
}

// Get  GET /category/:id
func (h *CategoryHandler) Get(c *fiber.Ctx) error {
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

// Create  POST /category  (admin)
func (h *CategoryHandler) Create(c *fiber.Ctx) error {
	var req dto.CategoryRequest
	if ok, err := bindJSON(c, &req, msgPostFail); !ok {
		return err
	}
	id, err := h.uc.Create(c.UserContext(), req)
	if err != nil {
		return response.FromError(c, msgPostFail, err)
	}
	return response.Success(c, http.StatusOK, msgPostOK, id)
}

// Update  PUT /category/:id  (admin)
func (h *CategoryHandler) Update(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgUpdateFail)
	if !ok {
		return err
	}
	var req dto.CategoryRequest
	if ok, err := bindJSON(c, &req, msgUpdateFail); !ok {
		return err
	}
	res, err := h.uc.Update(c.UserContext(), id, req)
	if err != nil {
		return response.FromError(c, msgUpdateFail, err)
	}
	return response.Success(c, http.StatusOK, msgUpdateOK, res)
}

// Delete  DELETE /category/:id  (admin)
func (h *CategoryHandler) Delete(c *fiber.Ctx) error {
	id, ok, err := paramID(c, "id", msgDeleteFail)
	if !ok {
		return err
	}
	if err := h.uc.Delete(c.UserContext(), id); err != nil {
		return response.FromError(c, msgDeleteFail, err)
	}
	return response.Success(c, http.StatusOK, msgDeleteOK, "")
}
