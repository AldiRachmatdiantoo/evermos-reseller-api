package dto

import (
	"mime/multipart"

	"evermos-mini/internal/domain"
)

const MaxProdukPhotos = 5

// CreateProdukRequest dikirim sebagai form-data. File foto dikirim di field "photos"
// (boleh lebih dari satu).
type CreateProdukRequest struct {
	NamaProduk    string                  `json:"nama_produk" form:"nama_produk" validate:"required,max=255"`
	CategoryID    uint                    `json:"category_id" form:"category_id" validate:"required,gt=0"`
	HargaReseller int                     `json:"harga_reseller" form:"harga_reseller" validate:"required,gt=0"`
	HargaKonsumen int                     `json:"harga_konsumen" form:"harga_konsumen" validate:"required,gt=0"`
	Stok          int                     `json:"stok" form:"stok" validate:"gte=0"`
	Deskripsi     string                  `json:"deskripsi" form:"deskripsi" validate:"omitempty,max=5000"`
	Photos        []*multipart.FileHeader `json:"-" form:"-"`
}

// UpdateProdukRequest: field yang tidak dikirim tidak diubah. Jika photos
// dikirim, semua foto lama diganti dengan yang baru.
type UpdateProdukRequest struct {
	NamaProduk    string                  `json:"nama_produk" form:"nama_produk" validate:"omitempty,max=255"`
	CategoryID    *uint                   `json:"category_id" form:"category_id" validate:"omitempty,gt=0"`
	HargaReseller *int                    `json:"harga_reseller" form:"harga_reseller" validate:"omitempty,gt=0"`
	HargaKonsumen *int                    `json:"harga_konsumen" form:"harga_konsumen" validate:"omitempty,gt=0"`
	Stok          *int                    `json:"stok" form:"stok" validate:"omitempty,gte=0"`
	Deskripsi     *string                 `json:"deskripsi" form:"deskripsi" validate:"omitempty,max=5000"`
	Photos        []*multipart.FileHeader `json:"-" form:"-"`
}

type FotoProdukResponse struct {
	ID       uint   `json:"id"`
	ProdukID uint   `json:"product_id"`
	URL      string `json:"url"`
}

type ProdukResponse struct {
	ID            uint                 `json:"id"`
	NamaProduk    string               `json:"nama_produk"`
	Slug          string               `json:"slug"`
	HargaReseller int                  `json:"harga_reseller"`
	HargaKonsumen int                  `json:"harga_konsumen"`
	Stok          int                  `json:"stok"`
	Deskripsi     string               `json:"deskripsi"`
	Toko          TokoResponse         `json:"toko"`
	Category      CategoryResponse     `json:"category"`
	Photos        []FotoProdukResponse `json:"photos"`
}

func ToProdukResponse(p *domain.Produk) ProdukResponse {
	photos := make([]FotoProdukResponse, 0, len(p.Photos))
	for _, f := range p.Photos {
		photos = append(photos, FotoProdukResponse{ID: f.ID, ProdukID: f.IDProduk, URL: f.URL})
	}
	return ProdukResponse{
		ID:            p.ID,
		NamaProduk:    p.NamaProduk,
		Slug:          p.Slug,
		HargaReseller: p.HargaReseller,
		HargaKonsumen: p.HargaKonsumen,
		Stok:          p.Stok,
		Deskripsi:     p.Deskripsi,
		Toko:          ToTokoResponse(&p.Toko),
		Category:      ToCategoryResponse(&p.Category),
		Photos:        photos,
	}
}
