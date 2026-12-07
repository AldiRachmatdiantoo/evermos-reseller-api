package repository

import (
	"context"
	"errors"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
)

type logProdukRepository struct {
	db *gorm.DB
}

func NewLogProdukRepository(db *gorm.DB) domain.LogProdukRepository {
	return &logProdukRepository{db: db}
}

func (r *logProdukRepository) Create(ctx context.Context, l *domain.LogProduk) error {
	return conn(ctx, r.db).Omit("Toko", "Category").Create(l).Error
}

type trxRepository struct {
	db *gorm.DB
}

func NewTrxRepository(db *gorm.DB) domain.TrxRepository {
	return &trxRepository{db: db}
}

func (r *trxRepository) Create(ctx context.Context, t *domain.Trx) error {
	// Detail disimpan terpisah lewat CreateDetails; relasi lain sudah ada di DB.
	return conn(ctx, r.db).Omit("User", "Alamat", "DetailTrx").Create(t).Error
}

func (r *trxRepository) CreateDetails(ctx context.Context, details []domain.DetailTrx) error {
	return conn(ctx, r.db).Omit("LogProduk", "Toko").Create(&details).Error
}

func (r *trxRepository) FindByIDAndUser(ctx context.Context, id, userID uint) (*domain.Trx, error) {
	var t domain.Trx
	err := r.withRelations(conn(ctx, r.db)).Where("id = ? AND id_user = ?", id, userID).First(&t).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("transaksi tidak ditemukan")
		}
		return nil, err
	}
	return &t, nil
}

func (r *trxRepository) ListByUser(ctx context.Context, userID uint, search string, offset, limit int) ([]domain.Trx, error) {
	q := r.withRelations(conn(ctx, r.db)).Where("id_user = ?", userID)
	if search = strings.TrimSpace(search); search != "" {
		q = q.Where("kode_invoice LIKE ?", "%"+escapeLike(search)+"%")
	}
	var list []domain.Trx
	err := q.Order("id DESC").Offset(offset).Limit(limit).Find(&list).Error
	return list, err
}

func (r *trxRepository) withRelations(db *gorm.DB) *gorm.DB {
	return db.Preload("Alamat").
		Preload("DetailTrx", func(db *gorm.DB) *gorm.DB { return db.Order("id ASC") }).
		Preload("DetailTrx.Toko").
		Preload("DetailTrx.LogProduk.Toko").
		Preload("DetailTrx.LogProduk.Category")
}
