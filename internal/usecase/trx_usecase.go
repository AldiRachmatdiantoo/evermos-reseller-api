package usecase

import (
	"context"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/apperror"
	"evermos-mini/internal/pkg/pagination"

	"github.com/google/uuid"
)

type TrxUsecase interface {
	List(ctx context.Context, userID uint, search string, p pagination.Params) (pagination.Result[dto.TrxResponse], error)
	Get(ctx context.Context, userID, id uint) (*dto.TrxResponse, error)
	Create(ctx context.Context, userID uint, req dto.CreateTrxRequest) (uint, error)
}

type trxUsecase struct {
	tx     domain.Transactor
	trx    domain.TrxRepository
	logs   domain.LogProdukRepository
	produk domain.ProdukRepository
	alamat domain.AlamatRepository
	tokos  domain.TokoRepository
}

func NewTrxUsecase(tx domain.Transactor, trx domain.TrxRepository, logs domain.LogProdukRepository,
	produk domain.ProdukRepository, alamat domain.AlamatRepository, tokos domain.TokoRepository) TrxUsecase {
	return &trxUsecase{tx: tx, trx: trx, logs: logs, produk: produk, alamat: alamat, tokos: tokos}
}

// List dan Get selalu memfilter id_user dari token, jadi transaksi user lain
// tidak pernah terlihat (dibalas 404).
func (uc *trxUsecase) List(ctx context.Context, userID uint, search string, p pagination.Params) (pagination.Result[dto.TrxResponse], error) {
	list, err := uc.trx.ListByUser(ctx, userID, search, p.Offset(), p.Limit)
	if err != nil {
		return pagination.Result[dto.TrxResponse]{}, err
	}
	res := make([]dto.TrxResponse, 0, len(list))
	for i := range list {
		res = append(res, dto.ToTrxResponse(&list[i]))
	}
	return pagination.NewResult(p, res), nil
}

func (uc *trxUsecase) Get(ctx context.Context, userID, id uint) (*dto.TrxResponse, error) {
	t, err := uc.trx.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	res := dto.ToTrxResponse(t)
	return &res, nil
}

// Create menjalankan seluruh proses dalam satu DB transaction. Jika satu
// langkah gagal (alamat salah, stok kurang, dll.), semua perubahan dibatalkan:
// stok kembali, log_produk dan trx tidak tersimpan.
func (uc *trxUsecase) Create(ctx context.Context, userID uint, req dto.CreateTrxRequest) (uint, error) {
	items := mergeItems(req.DetailTrx)

	// Toko pembeli dipakai untuk mencegah membeli produk sendiri.
	myToko, err := uc.tokos.FindByUserID(ctx, userID)
	if err != nil {
		return 0, err
	}

	var trxID uint
	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if _, err := uc.alamat.FindByIDAndUser(ctx, req.AlamatKirim, userID); err != nil {
			if apperror.StatusOf(err) == http.StatusNotFound {
				return apperror.BadRequest("alamat_kirim tidak ditemukan")
			}
			return err
		}

		details := make([]domain.DetailTrx, 0, len(items))
		total := 0
		for _, it := range items {
			p, err := uc.produk.FindByIDForUpdate(ctx, it.ProductID)
			if err != nil {
				if apperror.StatusOf(err) == http.StatusNotFound {
					return apperror.BadRequest(fmt.Sprintf("produk id %d tidak ditemukan", it.ProductID))
				}
				return err
			}
			if p.IDToko == myToko.ID {
				return apperror.BadRequest(fmt.Sprintf("tidak dapat membeli produk sendiri (%s)", p.NamaProduk))
			}
			if p.Stok < it.Kuantitas {
				return apperror.BadRequest(fmt.Sprintf("stok %s tidak mencukupi (tersisa %d)", p.NamaProduk, p.Stok))
			}
			if err := uc.produk.DecrementStock(ctx, p.ID, it.Kuantitas); err != nil {
				return err
			}

			// Snapshot produk saat transaksi, agar riwayat tidak berubah
			// walaupun produk diedit atau dihapus kemudian.
			log := &domain.LogProduk{
				IDProduk:      p.ID,
				NamaProduk:    p.NamaProduk,
				Slug:          p.Slug,
				HargaReseller: p.HargaReseller,
				HargaKonsumen: p.HargaKonsumen,
				Deskripsi:     p.Deskripsi,
				IDToko:        p.IDToko,
				IDCategory:    p.IDCategory,
			}
			if err := uc.logs.Create(ctx, log); err != nil {
				return err
			}

			subtotal := p.HargaKonsumen * it.Kuantitas
			total += subtotal
			details = append(details, domain.DetailTrx{
				IDLogProduk: log.ID,
				IDToko:      p.IDToko,
				Kuantitas:   it.Kuantitas,
				HargaTotal:  subtotal,
			})
		}

		t := &domain.Trx{
			IDUser:           userID,
			AlamatPengiriman: req.AlamatKirim,
			HargaTotal:       total,
			KodeInvoice:      newInvoiceCode(),
			MethodBayar:      strings.TrimSpace(req.MethodBayar),
		}
		if err := uc.trx.Create(ctx, t); err != nil {
			return err
		}
		for i := range details {
			details[i].IDTrx = t.ID
		}
		if err := uc.trx.CreateDetails(ctx, details); err != nil {
			return err
		}
		trxID = t.ID
		return nil
	})
	return trxID, err
}

// mergeItems menggabungkan produk yang sama dan mengurutkan berdasarkan id,
// agar urutan penguncian baris selalu sama dan tidak terjadi deadlock.
func mergeItems(in []dto.TrxItemRequest) []dto.TrxItemRequest {
	qty := map[uint]int{}
	for _, it := range in {
		qty[it.ProductID] += it.Kuantitas
	}
	out := make([]dto.TrxItemRequest, 0, len(qty))
	for id, q := range qty {
		out = append(out, dto.TrxItemRequest{ProductID: id, Kuantitas: q})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProductID < out[j].ProductID })
	return out
}

// newInvoiceCode contoh: INV-20261207-1A2B3C4D (unik dijaga unique index).
func newInvoiceCode() string {
	return fmt.Sprintf("INV-%s-%s", time.Now().Format("20060102"),
		strings.ToUpper(strings.ReplaceAll(uuid.NewString(), "-", "")[:8]))
}
