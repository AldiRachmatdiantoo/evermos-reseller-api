package usecase

import (
	"context"
	"errors"
	"log"
	"net/http"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/apperror"
	"evermos-mini/internal/pkg/hash"
)

type TokenGenerator interface {
	Generate(userID uint) (string, error)
}

type AuthUsecase interface {
	Register(ctx context.Context, req dto.RegisterRequest) error
	Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error)
}

type UserUsecase interface {
	GetProfile(ctx context.Context, userID uint) (*dto.ProfileResponse, error)
	UpdateProfile(ctx context.Context, userID uint, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error)
}

type userUsecase struct {
	tx      domain.Transactor
	users   domain.UserRepository
	tokos   domain.TokoRepository
	wilayah domain.WilayahService
	tokens  TokenGenerator
}

// NewUserUsecase mengembalikan satu implementasi untuk AuthUsecase dan UserUsecase.
func NewUserUsecase(tx domain.Transactor, users domain.UserRepository, tokos domain.TokoRepository,
	wilayah domain.WilayahService, tokens TokenGenerator) *userUsecase {
	return &userUsecase{tx: tx, users: users, tokos: tokos, wilayah: wilayah, tokens: tokens}
}

func (uc *userUsecase) Register(ctx context.Context, req dto.RegisterRequest) error {
	email := normalizeEmail(req.Email)
	noTelp := strings.TrimSpace(req.NoTelp)

	tgl, err := dto.ParseDate(req.TanggalLahir)
	if err != nil {
		return err
	}
	if err := uc.ensureUnique(ctx, email, noTelp, 0); err != nil {
		return err
	}
	if err := uc.validateWilayah(ctx, req.IDProvinsi, req.IDKota); err != nil {
		return err
	}

	hashed, err := hash.Password(req.KataSandi)
	if err != nil {
		return err
	}

	user := &domain.User{
		Nama:         strings.TrimSpace(req.Nama),
		KataSandi:    hashed,
		NoTelp:       noTelp,
		TanggalLahir: tgl,
		JenisKelamin: req.JenisKelamin,
		Tentang:      req.Tentang,
		Pekerjaan:    req.Pekerjaan,
		Email:        email,
		IDProvinsi:   req.IDProvinsi,
		IDKota:       req.IDKota,
	}

	// User dan toko dibuat bersamaan: jika toko gagal, user ikut dibatalkan.
	return uc.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := uc.users.Create(ctx, user); err != nil {
			return err
		}
		return uc.tokos.Create(ctx, &domain.Toko{IDUser: user.ID, NamaToko: "Toko " + user.Nama})
	})
}

func (uc *userUsecase) Login(ctx context.Context, req dto.LoginRequest) (*dto.LoginResponse, error) {
	// Pesan sama untuk no telp salah maupun sandi salah, agar tidak bisa
	// dipakai menebak no telp mana yang terdaftar.
	errInvalid := apperror.Unauthorized("no telepon atau kata sandi salah")

	user, err := uc.users.FindByNoTelp(ctx, strings.TrimSpace(req.NoTelp))
	if err != nil {
		if apperror.StatusOf(err) == http.StatusNotFound {
			return nil, errInvalid
		}
		return nil, err
	}
	if !hash.Check(user.KataSandi, req.KataSandi) {
		return nil, errInvalid
	}

	token, err := uc.tokens.Generate(user.ID)
	if err != nil {
		return nil, err
	}
	return &dto.LoginResponse{ProfileResponse: *uc.toProfile(ctx, user), Token: token}, nil
}

func (uc *userUsecase) GetProfile(ctx context.Context, userID uint) (*dto.ProfileResponse, error) {
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return uc.toProfile(ctx, user), nil
}

func (uc *userUsecase) UpdateProfile(ctx context.Context, userID uint, req dto.UpdateProfileRequest) (*dto.ProfileResponse, error) {
	// userID selalu dari token, jadi user hanya bisa mengubah dirinya sendiri.
	user, err := uc.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	email, noTelp := user.Email, user.NoTelp
	if req.Email != "" {
		email = normalizeEmail(req.Email)
	}
	if req.NoTelp != "" {
		noTelp = strings.TrimSpace(req.NoTelp)
	}
	if err := uc.ensureUnique(ctx, email, noTelp, user.ID); err != nil {
		return nil, err
	}

	if req.TanggalLahir != "" {
		tgl, err := dto.ParseDate(req.TanggalLahir)
		if err != nil {
			return nil, err
		}
		user.TanggalLahir = tgl
	}
	if req.IDProvinsi != "" || req.IDKota != "" {
		prov, kota := pick(req.IDProvinsi, user.IDProvinsi), pick(req.IDKota, user.IDKota)
		if err := uc.validateWilayah(ctx, prov, kota); err != nil {
			return nil, err
		}
		user.IDProvinsi, user.IDKota = prov, kota
	}
	if req.KataSandi != "" {
		hashed, err := hash.Password(req.KataSandi)
		if err != nil {
			return nil, err
		}
		user.KataSandi = hashed
	}

	user.Email, user.NoTelp = email, noTelp
	user.Nama = pick(strings.TrimSpace(req.Nama), user.Nama)
	user.JenisKelamin = pick(req.JenisKelamin, user.JenisKelamin)
	user.Tentang = pick(req.Tentang, user.Tentang)
	user.Pekerjaan = pick(req.Pekerjaan, user.Pekerjaan)

	if err := uc.users.Update(ctx, user); err != nil {
		return nil, err
	}
	return uc.toProfile(ctx, user), nil
}

func (uc *userUsecase) ensureUnique(ctx context.Context, email, noTelp string, excludeID uint) error {
	exists, err := uc.users.ExistsEmail(ctx, email, excludeID)
	if err != nil {
		return err
	}
	if exists {
		return apperror.Conflict("email sudah terdaftar")
	}
	exists, err = uc.users.ExistsNoTelp(ctx, noTelp, excludeID)
	if err != nil {
		return err
	}
	if exists {
		return apperror.Conflict("no telepon sudah terdaftar")
	}
	return nil
}

// validateWilayah memastikan provinsi dan kota ada dan kotanya berada di
// provinsi tersebut. Jika API wilayah sedang tidak bisa dihubungi,
// pengecekan dilewati agar pendaftaran tidak ikut gagal.
func (uc *userUsecase) validateWilayah(ctx context.Context, provID, kotaID string) error {
	if _, err := uc.wilayah.GetProvince(ctx, provID); err != nil {
		return wilayahErr(err, "id_provinsi tidak ditemukan")
	}
	city, err := uc.wilayah.GetCity(ctx, kotaID)
	if err != nil {
		return wilayahErr(err, "id_kota tidak ditemukan")
	}
	if city.ProvinceID != provID {
		return apperror.BadRequest("id_kota tidak berada di id_provinsi yang dipilih")
	}
	return nil
}

func wilayahErr(err error, notFoundMsg string) error {
	var appErr *apperror.Error
	if errors.As(err, &appErr) {
		if appErr.Code == http.StatusNotFound {
			return apperror.BadRequest(notFoundMsg)
		}
		return err
	}
	log.Printf("[WARN] validasi wilayah dilewati: %v", err)
	return nil
}

// toProfile melengkapi id provinsi/kota dengan namanya. Jika API wilayah
// gagal, nama dikosongkan tapi profil tetap dikembalikan.
func (uc *userUsecase) toProfile(ctx context.Context, u *domain.User) *dto.ProfileResponse {
	prov := &domain.Province{ID: u.IDProvinsi}
	if p, err := uc.wilayah.GetProvince(ctx, u.IDProvinsi); err == nil {
		prov = p
	}
	city := &domain.City{ID: u.IDKota, ProvinceID: u.IDProvinsi}
	if c, err := uc.wilayah.GetCity(ctx, u.IDKota); err == nil {
		city = c
	}
	return &dto.ProfileResponse{
		ID:           u.ID,
		Nama:         u.Nama,
		NoTelp:       u.NoTelp,
		TanggalLahir: dto.FormatDate(u.TanggalLahir),
		JenisKelamin: u.JenisKelamin,
		Tentang:      u.Tentang,
		Pekerjaan:    u.Pekerjaan,
		Email:        u.Email,
		IDProvinsi:   prov,
		IDKota:       city,
	}
}

func normalizeEmail(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// pick mengembalikan nilai baru jika diisi, selain itu nilai lama.
func pick(newVal, oldVal string) string {
	if newVal != "" {
		return newVal
	}
	return oldVal
}
