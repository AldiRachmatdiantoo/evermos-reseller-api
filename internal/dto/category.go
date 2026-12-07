package dto

import "evermos-mini/internal/domain"

type CategoryRequest struct {
	NamaCategory string `json:"nama_category" validate:"required,max=255"`
}

type CategoryResponse struct {
	ID           uint   `json:"id"`
	NamaCategory string `json:"nama_category"`
}

func ToCategoryResponse(c *domain.Category) CategoryResponse {
	return CategoryResponse{ID: c.ID, NamaCategory: c.NamaCategory}
}
