package repository

import (
	"context"
	"errors"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
)

type categoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) domain.CategoryRepository {
	return &categoryRepository{db: db}
}

func (r *categoryRepository) Create(ctx context.Context, c *domain.Category) error {
	return conn(ctx, r.db).Create(c).Error
}

func (r *categoryRepository) Update(ctx context.Context, c *domain.Category) error {
	return conn(ctx, r.db).Model(c).Select("nama_category").Updates(c).Error
}

func (r *categoryRepository) Delete(ctx context.Context, c *domain.Category) error {
	if err := conn(ctx, r.db).Delete(c).Error; err != nil {
		if isFKViolation(err) {
			return apperror.Conflict("kategori masih dipakai produk dan tidak dapat dihapus")
		}
		return err
	}
	return nil
}

func (r *categoryRepository) FindByID(ctx context.Context, id uint) (*domain.Category, error) {
	var c domain.Category
	if err := conn(ctx, r.db).First(&c, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("kategori tidak ditemukan")
		}
		return nil, err
	}
	return &c, nil
}

func (r *categoryRepository) List(ctx context.Context, search string) ([]domain.Category, error) {
	var list []domain.Category
	q := conn(ctx, r.db)
	if search = strings.TrimSpace(search); search != "" {
		q = q.Where("nama_category LIKE ?", "%"+escapeLike(search)+"%")
	}
	err := q.Order("id ASC").Find(&list).Error
	return list, err
}
