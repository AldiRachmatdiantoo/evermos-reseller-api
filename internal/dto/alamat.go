package dto

import "evermos-mini/internal/domain"

type CreateAlamatRequest struct {
	JudulAlamat  string `json:"judul_alamat" validate:"required,max=255"`
	NamaPenerima string `json:"nama_penerima" validate:"required,max=255"`
	NoTelp       string `json:"no_telp" validate:"required,numeric,min=9,max=15"`
	DetailAlamat string `json:"detail_alamat" validate:"required,max=1000"`
}

// UpdateAlamatRequest: field kosong berarti tidak diubah.
type UpdateAlamatRequest struct {
	JudulAlamat  string `json:"judul_alamat" validate:"omitempty,max=255"`
	NamaPenerima string `json:"nama_penerima" validate:"omitempty,max=255"`
	NoTelp       string `json:"no_telp" validate:"omitempty,numeric,min=9,max=15"`
	DetailAlamat string `json:"detail_alamat" validate:"omitempty,max=1000"`
}

type AlamatResponse struct {
	ID           uint   `json:"id"`
	JudulAlamat  string `json:"judul_alamat"`
	NamaPenerima string `json:"nama_penerima"`
	NoTelp       string `json:"no_telp"`
	DetailAlamat string `json:"detail_alamat"`
}

func ToAlamatResponse(a *domain.Alamat) AlamatResponse {
	return AlamatResponse{
		ID:           a.ID,
		JudulAlamat:  a.JudulAlamat,
		NamaPenerima: a.NamaPenerima,
		NoTelp:       a.NoTelp,
		DetailAlamat: a.DetailAlamat,
	}
}
