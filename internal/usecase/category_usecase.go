package usecase

import (
	"context"
	"strings"

	"evermos-mini/internal/domain"
	"evermos-mini/internal/dto"
)

// Pembatasan admin dilakukan oleh middleware AdminOnly di route POST/PUT/DELETE.
type CategoryUsecase interface {
	List(ctx context.Context, search string) ([]dto.CategoryResponse, error)
	Get(ctx context.Context, id uint) (*dto.CategoryResponse, error)
	Create(ctx context.Context, req dto.CategoryRequest) (uint, error)
	Update(ctx context.Context, id uint, req dto.CategoryRequest) (*dto.CategoryResponse, error)
	Delete(ctx context.Context, id uint) error
}

type categoryUsecase struct {
	categories domain.CategoryRepository
}

func NewCategoryUsecase(categories domain.CategoryRepository) CategoryUsecase {
	return &categoryUsecase{categories: categories}
}

func (uc *categoryUsecase) List(ctx context.Context, search string) ([]dto.CategoryResponse, error) {
	list, err := uc.categories.List(ctx, search)
	if err != nil {
		return nil, err
	}
	res := make([]dto.CategoryResponse, 0, len(list))
	for i := range list {
		res = append(res, dto.ToCategoryResponse(&list[i]))
	}
	return res, nil
}

func (uc *categoryUsecase) Get(ctx context.Context, id uint) (*dto.CategoryResponse, error) {
	c, err := uc.categories.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	res := dto.ToCategoryResponse(c)
	return &res, nil
}

func (uc *categoryUsecase) Create(ctx context.Context, req dto.CategoryRequest) (uint, error) {
	c := &domain.Category{NamaCategory: strings.TrimSpace(req.NamaCategory)}
	if err := uc.categories.Create(ctx, c); err != nil {
		return 0, err
	}
	return c.ID, nil
}

func (uc *categoryUsecase) Update(ctx context.Context, id uint, req dto.CategoryRequest) (*dto.CategoryResponse, error) {
	c, err := uc.categories.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	c.NamaCategory = strings.TrimSpace(req.NamaCategory)
	if err := uc.categories.Update(ctx, c); err != nil {
		return nil, err
	}
	res := dto.ToCategoryResponse(c)
	return &res, nil
}

func (uc *categoryUsecase) Delete(ctx context.Context, id uint) error {
	c, err := uc.categories.FindByID(ctx, id)
	if err != nil {
		return err
	}
	return uc.categories.Delete(ctx, c)
}
