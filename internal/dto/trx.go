package dto

import "evermos-mini/internal/domain"

const MaxTrxItems = 50

type TrxItemRequest struct {
	ProductID uint `json:"product_id" validate:"required,gt=0"`
	Kuantitas int  `json:"kuantitas" validate:"required,gt=0,max=1000"`
}

type CreateTrxRequest struct {
	MethodBayar string           `json:"method_bayar" validate:"required,max=255"`
	AlamatKirim uint             `json:"alamat_kirim" validate:"required,gt=0"`
	DetailTrx   []TrxItemRequest `json:"detail_trx" validate:"required,min=1,max=50,dive"`
}

// LogProdukResponse menampilkan data produk saat dibeli (dari log_produk),
// bukan data produk terkini. ID berisi id produk aslinya.
type LogProdukResponse struct {
	ID            uint             `json:"id"`
	NamaProduk    string           `json:"nama_produk"`
	Slug          string           `json:"slug"`
	HargaReseller int              `json:"harga_reseller"`
	HargaKonsumen int              `json:"harga_konsumen"`
	Deskripsi     string           `json:"deskripsi"`
	Toko          TokoResponse     `json:"toko"`
	Category      CategoryResponse `json:"category"`
}

type DetailTrxResponse struct {
	Product    LogProdukResponse `json:"product"`
	Toko       TokoResponse      `json:"toko"`
	Kuantitas  int               `json:"kuantitas"`
	HargaTotal int               `json:"harga_total"`
}

type TrxResponse struct {
	ID          uint                `json:"id"`
	HargaTotal  int                 `json:"harga_total"`
	KodeInvoice string              `json:"kode_invoice"`
	MethodBayar string              `json:"method_bayar"`
	AlamatKirim AlamatResponse      `json:"alamat_kirim"`
	DetailTrx   []DetailTrxResponse `json:"detail_trx"`
	CreatedAt   string              `json:"created_at"`
}

func ToTrxResponse(t *domain.Trx) TrxResponse {
	details := make([]DetailTrxResponse, 0, len(t.DetailTrx))
	for i := range t.DetailTrx {
		d := &t.DetailTrx[i]
		l := &d.LogProduk
		details = append(details, DetailTrxResponse{
			Product: LogProdukResponse{
				ID:            l.IDProduk,
				NamaProduk:    l.NamaProduk,
				Slug:          l.Slug,
				HargaReseller: l.HargaReseller,
				HargaKonsumen: l.HargaKonsumen,
				Deskripsi:     l.Deskripsi,
				Toko:          ToTokoResponse(&l.Toko),
				Category:      ToCategoryResponse(&l.Category),
			},
			Toko:       ToTokoResponse(&d.Toko),
			Kuantitas:  d.Kuantitas,
			HargaTotal: d.HargaTotal,
		})
	}
	return TrxResponse{
		ID:          t.ID,
		HargaTotal:  t.HargaTotal,
		KodeInvoice: t.KodeInvoice,
		MethodBayar: t.MethodBayar,
		AlamatKirim: ToAlamatResponse(&t.Alamat),
		DetailTrx:   details,
		CreatedAt:   t.CreatedAt.Format("2006-01-02 15:04:05"),
	}
}
