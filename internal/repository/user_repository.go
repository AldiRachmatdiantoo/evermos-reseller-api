package repository

import (
	"context"
	"errors"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/pkg/apperror"

	"gorm.io/gorm"
)

var errDuplicateUser = apperror.Conflict("email atau no telepon sudah terdaftar")

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) domain.UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, u *domain.User) error {
	if err := conn(ctx, r.db).Create(u).Error; err != nil {
		if isDuplicate(err) {
			return errDuplicateUser
		}
		return err
	}
	return nil
}

func (r *userRepository) Update(ctx context.Context, u *domain.User) error {
	// Select("*") agar field bernilai kosong/false juga ikut tersimpan.
	err := conn(ctx, r.db).Model(u).Select("*").Omit("id", "is_admin", "created_at").Updates(u).Error
	if err != nil {
		if isDuplicate(err) {
			return errDuplicateUser
		}
		return err
	}
	return nil
}

func (r *userRepository) FindByID(ctx context.Context, id uint) (*domain.User, error) {
	return r.findOne(ctx, "id = ?", id)
}

func (r *userRepository) FindByNoTelp(ctx context.Context, noTelp string) (*domain.User, error) {
	return r.findOne(ctx, "notelp = ?", noTelp)
}

func (r *userRepository) findOne(ctx context.Context, query string, args ...any) (*domain.User, error) {
	var u domain.User
	if err := conn(ctx, r.db).Where(query, args...).First(&u).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, apperror.NotFound("user tidak ditemukan")
		}
		return nil, err
	}
	return &u, nil
}

func (r *userRepository) ExistsEmail(ctx context.Context, email string, excludeID uint) (bool, error) {
	return r.exists(ctx, "email = ?", email, excludeID)
}

func (r *userRepository) ExistsNoTelp(ctx context.Context, noTelp string, excludeID uint) (bool, error) {
	return r.exists(ctx, "notelp = ?", noTelp, excludeID)
}

func (r *userRepository) exists(ctx context.Context, query string, value any, excludeID uint) (bool, error) {
	var count int64
	q := conn(ctx, r.db).Model(&domain.User{}).Where(query, value)
	if excludeID != 0 {
		q = q.Where("id <> ?", excludeID)
	}
	err := q.Count(&count).Error
	return count > 0, err
}

func (r *userRepository) IsAdmin(ctx context.Context, id uint) (bool, error) {
	var isAdmin bool
	err := conn(ctx, r.db).Model(&domain.User{}).
		Select("is_admin").Where("id = ?", id).Scan(&isAdmin).Error
	return isAdmin, err
}
