package repository

import (
	"context"
	"errors"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
)

type alamatRepository struct {
	db *gorm.DB
}

func NewAlamatRepository(db *gorm.DB) domain.AlamatRepository {
	return &alamatRepository{db: db}
}

func (r *alamatRepository) Create(ctx context.Context, a *domain.Alamat) error {
	return conn(ctx, r.db).Create(a).Error
}

func (r *alamatRepository) Update(ctx context.Context, a *domain.Alamat) error {
	return conn(ctx, r.db).Model(a).
		Select("judul_alamat", "nama_penerima", "no_telp", "detail_alamat").Updates(a).Error
}

func (r *alamatRepository) Delete(ctx context.Context, a *domain.Alamat) error {
	if err := conn(ctx, r.db).Delete(a).Error; err != nil {
		if isFKViolation(err) {
			return apperror.Conflict("alamat sudah dipakai di transaksi dan tidak dapat dihapus")
		}
		return err
	}
	return nil
}

func (r *alamatRepository) FindByIDAndUser(ctx context.Context, id, userID uint) (*domain.Alamat, error) {
	var a domain.Alamat
	err := conn(ctx, r.db).Where("id = ? AND id_user = ?", id, userID).First(&a).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("alamat tidak ditemukan")
		}
		return nil, err
	}
	return &a, nil
}

func (r *alamatRepository) ListByUser(ctx context.Context, userID uint, judul string) ([]domain.Alamat, error) {
	var list []domain.Alamat
	q := conn(ctx, r.db).Where("id_user = ?", userID)
	if judul = strings.TrimSpace(judul); judul != "" {
		q = q.Where("judul_alamat LIKE ?", "%"+escapeLike(judul)+"%")
	}
	err := q.Order("id DESC").Find(&list).Error
	return list, err
}

// escapeLike mencegah % dan _ dari input user dianggap wildcard.
func escapeLike(s string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(s)
}
