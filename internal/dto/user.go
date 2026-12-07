package dto

import (
	"strings"
	"time"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"
)

// DateLayout adalah format tanggal_Lahir di Postman collection (dd/mm/yyyy).
const DateLayout = "02/01/2006"

type RegisterRequest struct {
	Nama         string `json:"nama" validate:"required,max=255"`
	KataSandi    string `json:"kata_sandi" validate:"required,min=6,max=72"`
	NoTelp       string `json:"no_telp" validate:"required,numeric,min=9,max=15"`
	TanggalLahir string `json:"tanggal_Lahir" validate:"required"`
	JenisKelamin string `json:"jenis_kelamin" validate:"omitempty,max=20"`
	Tentang      string `json:"tentang" validate:"omitempty,max=1000"`
	Pekerjaan    string `json:"pekerjaan" validate:"omitempty,max=255"`
	Email        string `json:"email" validate:"required,email,max=255"`
	IDProvinsi   string `json:"id_provinsi" validate:"required,numeric,max=10"`
	IDKota       string `json:"id_kota" validate:"required,numeric,max=10"`
}

type LoginRequest struct {
	NoTelp    string `json:"no_telp" validate:"required"`
	KataSandi string `json:"kata_sandi" validate:"required"`
}

// UpdateProfileRequest: field kosong berarti tidak diubah.
type UpdateProfileRequest struct {
	Nama         string `json:"nama" validate:"omitempty,max=255"`
	KataSandi    string `json:"kata_sandi" validate:"omitempty,min=6,max=72"`
	NoTelp       string `json:"no_telp" validate:"omitempty,numeric,min=9,max=15"`
	TanggalLahir string `json:"tanggal_Lahir"`
	JenisKelamin string `json:"jenis_kelamin" validate:"omitempty,max=20"`
	Tentang      string `json:"tentang" validate:"omitempty,max=1000"`
	Pekerjaan    string `json:"pekerjaan" validate:"omitempty,max=255"`
	Email        string `json:"email" validate:"omitempty,email,max=255"`
	IDProvinsi   string `json:"id_provinsi" validate:"omitempty,numeric,max=10"`
	IDKota       string `json:"id_kota" validate:"omitempty,numeric,max=10"`
}

type ProfileResponse struct {
	ID           uint             `json:"id"`
	Nama         string           `json:"nama"`
	NoTelp       string           `json:"no_telp"`
	TanggalLahir string           `json:"tanggal_Lahir"`
	JenisKelamin string           `json:"jenis_kelamin"`
	Tentang      string           `json:"tentang"`
	Pekerjaan    string           `json:"pekerjaan"`
	Email        string           `json:"email"`
	IDProvinsi   *domain.Province `json:"id_provinsi"`
	IDKota       *domain.City     `json:"id_kota"`
}

type LoginResponse struct {
	ProfileResponse
	Token string `json:"token"`
}

// ParseDate menerima dd/mm/yyyy (format Postman) atau yyyy-mm-dd.
func ParseDate(s string) (*time.Time, error) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{DateLayout, "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			if t.After(time.Now()) {
				return nil, apperror.BadRequest("tanggal_Lahir tidak boleh di masa depan")
			}
			return &t, nil
		}
	}
	return nil, apperror.BadRequest("format tanggal_Lahir harus dd/mm/yyyy")
}

func FormatDate(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format(DateLayout)
}
