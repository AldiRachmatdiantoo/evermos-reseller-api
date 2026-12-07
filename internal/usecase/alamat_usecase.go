package usecase

import (
	"context"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
)

// Semua method menerima userID dari token. Alamat milik user lain selalu
// dianggap "tidak ditemukan", sehingga user tidak bisa membaca, mengubah,
// atau menghapusnya, dan juga tidak bisa menebak id mana yang ada.
type AlamatUsecase interface {
	List(ctx context.Context, userID uint, judul string) ([]dto.AlamatResponse, error)
	Get(ctx context.Context, userID, id uint) (*dto.AlamatResponse, error)
	Create(ctx context.Context, userID uint, req dto.CreateAlamatRequest) (uint, error)
	Update(ctx context.Context, userID, id uint, req dto.UpdateAlamatRequest) (*dto.AlamatResponse, error)
	Delete(ctx context.Context, userID, id uint) error
}

type alamatUsecase struct {
	alamat domain.AlamatRepository
}

func NewAlamatUsecase(alamat domain.AlamatRepository) AlamatUsecase {
	return &alamatUsecase{alamat: alamat}
}

func (uc *alamatUsecase) List(ctx context.Context, userID uint, judul string) ([]dto.AlamatResponse, error) {
	list, err := uc.alamat.ListByUser(ctx, userID, judul)
	if err != nil {
		return nil, err
	}
	res := make([]dto.AlamatResponse, 0, len(list))
	for i := range list {
		res = append(res, dto.ToAlamatResponse(&list[i]))
	}
	return res, nil
}

func (uc *alamatUsecase) Get(ctx context.Context, userID, id uint) (*dto.AlamatResponse, error) {
	a, err := uc.alamat.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	res := dto.ToAlamatResponse(a)
	return &res, nil
}

func (uc *alamatUsecase) Create(ctx context.Context, userID uint, req dto.CreateAlamatRequest) (uint, error) {
	a := &domain.Alamat{
		IDUser:       userID,
		JudulAlamat:  strings.TrimSpace(req.JudulAlamat),
		NamaPenerima: strings.TrimSpace(req.NamaPenerima),
		NoTelp:       strings.TrimSpace(req.NoTelp),
		DetailAlamat: strings.TrimSpace(req.DetailAlamat),
	}
	if err := uc.alamat.Create(ctx, a); err != nil {
		return 0, err
	}
	return a.ID, nil
}

func (uc *alamatUsecase) Update(ctx context.Context, userID, id uint, req dto.UpdateAlamatRequest) (*dto.AlamatResponse, error) {
	a, err := uc.alamat.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return nil, err
	}
	a.JudulAlamat = pick(strings.TrimSpace(req.JudulAlamat), a.JudulAlamat)
	a.NamaPenerima = pick(strings.TrimSpace(req.NamaPenerima), a.NamaPenerima)
	a.NoTelp = pick(strings.TrimSpace(req.NoTelp), a.NoTelp)
	a.DetailAlamat = pick(strings.TrimSpace(req.DetailAlamat), a.DetailAlamat)

	if err := uc.alamat.Update(ctx, a); err != nil {
		return nil, err
	}
	res := dto.ToAlamatResponse(a)
	return &res, nil
}

func (uc *alamatUsecase) Delete(ctx context.Context, userID, id uint) error {
	a, err := uc.alamat.FindByIDAndUser(ctx, id, userID)
	if err != nil {
		return err
	}
	return uc.alamat.Delete(ctx, a)
}
