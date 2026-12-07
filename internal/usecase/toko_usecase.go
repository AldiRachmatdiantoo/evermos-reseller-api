package usecase

import (
	"context"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
	"evermos-mini/internal/pkg/apperror"
	"evermos-mini/internal/pkg/pagination"
)

type TokoUsecase interface {
	GetMine(ctx context.Context, userID uint) (*dto.MyTokoResponse, error)
	List(ctx context.Context, nama string, p pagination.Params) (pagination.Result[dto.TokoResponse], error)
	Get(ctx context.Context, id uint) (*dto.TokoResponse, error)
	Update(ctx context.Context, userID, tokoID uint, req dto.UpdateTokoRequest) (*dto.TokoResponse, error)
}

type tokoUsecase struct {
	tokos   domain.TokoRepository
	storage domain.FileStorage
}

func NewTokoUsecase(tokos domain.TokoRepository, storage domain.FileStorage) TokoUsecase {
	return &tokoUsecase{tokos: tokos, storage: storage}
}

func (uc *tokoUsecase) GetMine(ctx context.Context, userID uint) (*dto.MyTokoResponse, error) {
	t, err := uc.tokos.FindByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &dto.MyTokoResponse{TokoResponse: dto.ToTokoResponse(t), UserID: t.IDUser}, nil
}

func (uc *tokoUsecase) List(ctx context.Context, nama string, p pagination.Params) (pagination.Result[dto.TokoResponse], error) {
	list, err := uc.tokos.List(ctx, nama, p.Offset(), p.Limit)
	if err != nil {
		return pagination.Result[dto.TokoResponse]{}, err
	}
	res := make([]dto.TokoResponse, 0, len(list))
	for i := range list {
		res = append(res, dto.ToTokoResponse(&list[i]))
	}
	return pagination.NewResult(p, res), nil
}

func (uc *tokoUsecase) Get(ctx context.Context, id uint) (*dto.TokoResponse, error) {
	t, err := uc.tokos.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := dto.ToTokoResponse(t)
	return &res, nil
}

func (uc *tokoUsecase) Update(ctx context.Context, userID, tokoID uint, req dto.UpdateTokoRequest) (*dto.TokoResponse, error) {
	nama := strings.TrimSpace(req.NamaToko)
	if nama == "" && req.Photo == nil {
		return nil, apperror.BadRequest("isi nama_toko atau photo")
	}

	t, err := uc.tokos.FindByID(ctx, tokoID)
	if err != nil {
		return nil, err
	}
	// Toko boleh dilihat semua user, tapi hanya pemiliknya yang boleh mengubah.
	if t.IDUser != userID {
		return nil, apperror.Forbidden("anda tidak memiliki akses ke toko ini")
	}

	oldFoto := t.URLFoto
	if req.Photo != nil {
		url, err := uc.storage.SaveImage(req.Photo)
		if err != nil {
			return nil, err
		}
		t.URLFoto = url
	}
	t.NamaToko = pick(nama, t.NamaToko)

	if err := uc.tokos.Update(ctx, t); err != nil {
		if req.Photo != nil {
			uc.storage.Remove(t.URLFoto) // batalkan file baru agar tidak jadi sampah
		}
		return nil, err
	}
	if req.Photo != nil && oldFoto != "" {
		uc.storage.Remove(oldFoto)
	}
	res := dto.ToTokoResponse(t)
	return &res, nil
}
