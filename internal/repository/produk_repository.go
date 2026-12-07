package repository

import (
	"context"
	"errors"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type produkRepository struct {
	db *gorm.DB
}

func NewProdukRepository(db *gorm.DB) domain.ProdukRepository {
	return &produkRepository{db: db}
}

func (r *produkRepository) Create(ctx context.Context, p *domain.Produk) error {
	// Omit relasi belongs-to agar GORM tidak mencoba membuat ulang toko/kategori.
	return conn(ctx, r.db).Omit("Toko", "Category").Create(p).Error
}

func (r *produkRepository) Update(ctx context.Context, p *domain.Produk) error {
	return conn(ctx, r.db).Model(p).Select(
		"nama_produk", "slug", "harga_reseller", "harga_konsumen", "stok", "deskripsi", "id_category",
	).Updates(p).Error
}

func (r *produkRepository) ReplacePhotos(ctx context.Context, produkID uint, photos []domain.FotoProduk) error {
	db := conn(ctx, r.db)
	if err := db.Where("id_produk = ?", produkID).Delete(&domain.FotoProduk{}).Error; err != nil {
		return err
	}
	if len(photos) == 0 {
		return nil
	}
	for i := range photos {
		photos[i].IDProduk = produkID
	}
	return db.Create(&photos).Error
}

func (r *produkRepository) Delete(ctx context.Context, p *domain.Produk) error {
	// foto_produk ikut terhapus lewat ON DELETE CASCADE. log_produk tidak
	// punya FK ke produk, jadi riwayat transaksi tetap aman.
	return conn(ctx, r.db).Delete(p).Error
}

func (r *produkRepository) FindByID(ctx context.Context, id uint) (*domain.Produk, error) {
	var p domain.Produk
	err := r.withRelations(conn(ctx, r.db)).First(&p, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("produk tidak ditemukan")
		}
		return nil, err
	}
	return &p, nil
}

func (r *produkRepository) List(ctx context.Context, f domain.ProdukFilter, offset, limit int) ([]domain.Produk, error) {
	q := r.withRelations(conn(ctx, r.db))
	if nama := strings.TrimSpace(f.Nama); nama != "" {
		q = q.Where("nama_produk LIKE ?", "%"+escapeLike(nama)+"%")
	}
	if f.CategoryID != 0 {
		q = q.Where("id_category = ?", f.CategoryID)
	}
	if f.TokoID != 0 {
		q = q.Where("id_toko = ?", f.TokoID)
	}
	if f.MinHarga > 0 {
		q = q.Where("harga_konsumen >= ?", f.MinHarga)
	}
	if f.MaxHarga > 0 {
		q = q.Where("harga_konsumen <= ?", f.MaxHarga)
	}

	var list []domain.Produk
	err := q.Order("id DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, err
}

func (r *produkRepository) FindByIDForUpdate(ctx context.Context, id uint) (*domain.Produk, error) {
	var p domain.Produk
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).First(&p, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("produk tidak ditemukan")
		}
		return nil, err
	}
	return &p, nil
}

func (r *produkRepository) DecrementStock(ctx context.Context, id uint, qty int) error {
	// Kondisi stok >= qty di WHERE menjadi pengaman terakhir agar stok tidak minus.
	res := conn(ctx, r.db).Model(&domain.Produk{}).
		Where("id = ? AND stok >= ?", id, qty).
		Update("stok", gorm.Expr("stok - ?", qty))
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return apperror.BadRequest("stok produk tidak mencukupi")
	}
	return nil
}

func (r *produkRepository) withRelations(db *gorm.DB) *gorm.DB {
	return db.Preload("Toko").Preload("Category").Preload("Photos", func(db *gorm.DB) *gorm.DB {
		return db.Order("id ASC")
	})
}
