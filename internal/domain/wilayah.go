package domain

import "context"

// Data wilayah berasal dari API eksternal emsifa, bukan dari database kita.

type Province struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type City struct {
	ID         string `json:"id"`
	ProvinceID string `json:"province_id"`
	Name       string `json:"name"`
}

type WilayahService interface {
	ListProvinces(ctx context.Context) ([]Province, error)
	ListCities(ctx context.Context, provinceID string) ([]City, error)
	GetProvince(ctx context.Context, id string) (*Province, error)
	GetCity(ctx context.Context, id string) (*City, error)
}
