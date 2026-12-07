package repository

import (
	"context"
	"errors"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
)

type tokoRepository struct {
	db *gorm.DB
}

func NewTokoRepository(db *gorm.DB) domain.TokoRepository {
	return &tokoRepository{db: db}
}

func (r *tokoRepository) Create(ctx context.Context, t *domain.Toko) error {
	return conn(ctx, r.db).Create(t).Error
}

func (r *tokoRepository) Update(ctx context.Context, t *domain.Toko) error {
	return conn(ctx, r.db).Model(t).Select("nama_toko", "url_foto").Updates(t).Error
}

func (r *tokoRepository) FindByID(ctx context.Context, id uint) (*domain.Toko, error) {
	return r.findOne(ctx, "id = ?", id)
}

func (r *tokoRepository) FindByUserID(ctx context.Context, userID uint) (*domain.Toko, error) {
	return r.findOne(ctx, "id_user = ?", userID)
}

func (r *tokoRepository) findOne(ctx context.Context, query string, args ...any) (*domain.Toko, error) {
	var t domain.Toko
	if err := conn(ctx, r.db).Where(query, args...).First(&t).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("toko tidak ditemukan")
		}
		return nil, err
	}
	return &t, nil
}

func (r *tokoRepository) List(ctx context.Context, nama string, offset, limit int) ([]domain.Toko, error) {
	var list []domain.Toko
	q := conn(ctx, r.db)
	if nama = strings.TrimSpace(nama); nama != "" {
		q = q.Where("nama_toko LIKE ?", "%"+escapeLike(nama)+"%")
	}
	err := q.Order("id ASC").Offset(offset).Limit(limit).Find(&list).Error
	return list, err
}
