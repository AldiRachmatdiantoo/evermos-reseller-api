package dto

import (
	"mime/multipart"

	"evermos-mini/internal/domain"
)

// UpdateTokoRequest dikirim sebagai form-data: nama_toko (teks) dan photo (file).
type UpdateTokoRequest struct {
	NamaToko string                `json:"nama_toko" form:"nama_toko" validate:"omitempty,max=255"`
	Photo    *multipart.FileHeader `json:"-" form:"-"`
}

type TokoResponse struct {
	ID       uint   `json:"id"`
	NamaToko string `json:"nama_toko"`
	URLFoto  string `json:"url_foto"`
}

type MyTokoResponse struct {
	TokoResponse
	UserID uint `json:"user_id"`
}

func ToTokoResponse(t *domain.Toko) TokoResponse {
	return TokoResponse{ID: t.ID, NamaToko: t.NamaToko, URLFoto: t.URLFoto}
}
