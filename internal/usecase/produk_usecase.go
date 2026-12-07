package usecase

import (
	"context"
	"fmt"
	"mime/multipart"
	"net/http"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/apperror"
	"evermos-mini/internal/pkg/pagination"

	"github.com/gosimple/slug"
)

type ProdukUsecase interface {
	List(ctx context.Context, f domain.ProdukFilter, p pagination.Params) (pagination.Result[dto.ProdukResponse], error)
	Get(ctx context.Context, id uint) (*dto.ProdukResponse, error)
	Create(ctx context.Context, userID uint, req dto.CreateProdukRequest) (uint, error)
	Update(ctx context.Context, userID, id uint, req dto.UpdateProdukRequest) (*dto.ProdukResponse, error)
	Delete(ctx context.Context, userID, id uint) error
}

type produkUsecase struct {
	tx         domain.Transactor
	produk     domain.ProdukRepository
	tokos      domain.TokoRepository
	categories domain.CategoryRepository
	storage    domain.FileStorage
}

func NewProdukUsecase(tx domain.Transactor, produk domain.ProdukRepository, tokos domain.TokoRepository,
	categories domain.CategoryRepository, storage domain.FileStorage) ProdukUsecase {
	return &produkUsecase{tx: tx, produk: produk, tokos: tokos, categories: categories, storage: storage}
}

func (uc *produkUsecase) List(ctx context.Context, f domain.ProdukFilter, p pagination.Params) (pagination.Result[dto.ProdukResponse], error) {
	if f.MinHarga > 0 && f.MaxHarga > 0 && f.MinHarga > f.MaxHarga {
		return pagination.Result[dto.ProdukResponse]{}, apperror.BadRequest("min_harga tidak boleh lebih besar dari max_harga")
	}
	list, err := uc.produk.List(ctx, f, p.Offset(), p.Limit)
	if err != nil {
		return pagination.Result[dto.ProdukResponse]{}, err
	}
	res := make([]dto.ProdukResponse, 0, len(list))
	for i := range list {
		res = append(res, dto.ToProdukResponse(&list[i]))
	}
	return pagination.NewResult(p, res), nil
}

func (uc *produkUsecase) Get(ctx context.Context, id uint) (*dto.ProdukResponse, error) {
	p, err := uc.produk.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := dto.ToProdukResponse(p)
	return &res, nil
}

func (uc *produkUsecase) Create(ctx context.Context, userID uint, req dto.CreateProdukRequest) (uint, error) {
	if len(req.Photos) == 0 {
		return 0, apperror.BadRequest("minimal satu foto produk (field photos)")
	}
	if err := checkPhotoCount(req.Photos); err != nil {
		return 0, err
	}
	if err := checkHarga(req.HargaReseller, req.HargaKonsumen); err != nil {
		return 0, err
	}
	// Produk selalu masuk ke toko milik user yang login.
	toko, err := uc.tokos.FindByUserID(ctx, userID)
	if err != nil {
		return 0, err
	}
	if err := uc.ensureCategory(ctx, req.CategoryID); err != nil {
		return 0, err
	}

	urls, err := uc.saveAll(req.Photos)
	if err != nil {
		return 0, err
	}
	nama := strings.TrimSpace(req.NamaProduk)
	p := &domain.Produk{
		NamaProduk:    nama,
		Slug:          slug.Make(nama),
		HargaReseller: req.HargaReseller,
		HargaKonsumen: req.HargaKonsumen,
		Stok:          req.Stok,
		Deskripsi:     strings.TrimSpace(req.Deskripsi),
		IDToko:        toko.ID,
		IDCategory:    req.CategoryID,
		Photos:        toFotos(urls),
	}
	if err := uc.produk.Create(ctx, p); err != nil {
		uc.removeAll(urls)
		return 0, err
	}
	return p.ID, nil
}

func (uc *produkUsecase) Update(ctx context.Context, userID, id uint, req dto.UpdateProdukRequest) (*dto.ProdukResponse, error) {
	if err := checkPhotoCount(req.Photos); err != nil {
		return nil, err
	}
	p, err := uc.ownedProduk(ctx, userID, id)
	if err != nil {
		return nil, err
	}

	if nama := strings.TrimSpace(req.NamaProduk); nama != "" {
		p.NamaProduk, p.Slug = nama, slug.Make(nama)
	}
	if req.CategoryID != nil && *req.CategoryID != p.IDCategory {
		if err := uc.ensureCategory(ctx, *req.CategoryID); err != nil {
			return nil, err
		}
		p.IDCategory = *req.CategoryID
	}
	if req.HargaReseller != nil {
		p.HargaReseller = *req.HargaReseller
	}
	if req.HargaKonsumen != nil {
		p.HargaKonsumen = *req.HargaKonsumen
	}
	if req.Stok != nil {
		p.Stok = *req.Stok
	}
	if req.Deskripsi != nil {
		p.Deskripsi = strings.TrimSpace(*req.Deskripsi)
	}
	if err := checkHarga(p.HargaReseller, p.HargaKonsumen); err != nil {
		return nil, err
	}

	var newURLs []string
	if len(req.Photos) > 0 {
		if newURLs, err = uc.saveAll(req.Photos); err != nil {
			return nil, err
		}
	}
	oldPhotos := p.Photos

	err = uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.produk.Update(ctx, p); err != nil {
			return err
		}
		if newURLs != nil {
			return uc.produk.ReplacePhotos(ctx, p.ID, toFotos(newURLs))
		}
		return nil
	})
	if err != nil {
		uc.removeAll(newURLs)
		return nil, err
	}
	// File lama baru dihapus setelah DB berhasil diperbarui.
	if newURLs != nil {
		for _, f := range oldPhotos {
			uc.storage.Remove(f.URL)
		}
	}
	return uc.Get(ctx, p.ID)
}

func (uc *produkUsecase) Delete(ctx context.Context, userID, id uint) error {
	p, err := uc.ownedProduk(ctx, userID, id)
	if err != nil {
		return err
	}
	if err := uc.produk.Delete(ctx, p); err != nil {
		return err
	}
	for _, f := range p.Photos {
		uc.storage.Remove(f.URL)
	}
	return nil
}

// ownedProduk memastikan produk ada dan dimiliki toko user yang login.
// Produk bisa dilihat publik, jadi milik orang lain dibalas 403, bukan 404.
func (uc *produkUsecase) ownedProduk(ctx context.Context, userID, id uint) (*domain.Produk, error) {
	p, err := uc.produk.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	toko, err := uc.tokos.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if p.IDToko != toko.ID {
		return nil, apperror.Forbidden("anda tidak memiliki akses ke produk ini")
	}
	return p, nil
}

func (uc *produkUsecase) ensureCategory(ctx context.Context, id uint) error {
	if _, err := uc.categories.FindByID(ctx, id); err != nil {
		if apperror.StatusOf(err) == http.StatusNotFound {
			return apperror.BadRequest("category_id tidak ditemukan")
		}
		return err
	}
	return nil
}

// saveAll menyimpan semua foto. Jika satu gagal, yang sudah tersimpan dihapus.
func (uc *produkUsecase) saveAll(files []*multipart.FileHeader) ([]string, error) {
	urls := make([]string, 0, len(files))
	for _, fh := range files {
		url, err := uc.storage.SaveImage(fh)
		if err != nil {
			uc.removeAll(urls)
			return nil, err
		}
		urls = append(urls, url)
	}
	return urls, nil
}

func (uc *produkUsecase) removeAll(urls []string) {
	for _, u := range urls {
		uc.storage.Remove(u)
	}
}

func toFotos(urls []string) []domain.FotoProduk {
	fotos := make([]domain.FotoProduk, 0, len(urls))
	for _, u := range urls {
		fotos = append(fotos, domain.FotoProduk{URL: u})
	}
	return fotos
}

func checkPhotoCount(files []*multipart.FileHeader) error {
	if len(files) > dto.MaxProdukPhotos {
		return apperror.BadRequest(fmt.Sprintf("maksimal %d foto per produk", dto.MaxProdukPhotos))
	}
	return nil
}

// Harga reseller adalah harga modal reseller, jadi tidak boleh melebihi harga konsumen.
func checkHarga(reseller, konsumen int) error {
	if reseller > konsumen {
		return apperror.BadRequest("harga_reseller tidak boleh lebih besar dari harga_konsumen")
	}
	return nil
}
