package usecase

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"secret-santa/internal/pkg/dberrors"
	"secret-santa/internal/pkg/repository"
	"secret-santa/internal/pkg/types"
)

type RegionUsecase struct {
	repository repository.RegionRepositoryI
}

func NewRegionUsecase(RegionRepository repository.RegionRepositoryI) *RegionUsecase {
	return &RegionUsecase{repository: RegionRepository}
}

// CreateRegion - обработка создания региона
func (u *RegionUsecase) CreateRegion(ctx context.Context, request types.RegionRequest) (types.StandardResponse[types.RegionDomain], *types.AppError) {
	newRegion, err := u.repository.Create(ctx, types.RegionModel{Name: request.Name, Description: request.Description, Currency: request.Currency})
	if err != nil {
		appError := dberrors.Map(err, "Ошибка создания региона", "Ошибка записи региона в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Имя региона уже занято"
		}
		return types.StandardResponse[types.RegionDomain]{}, appError
	}
	return types.StandardResponse[types.RegionDomain]{
		Message: "Регион создан",
		Details: types.RegionModelToDomain(newRegion),
	}, nil
}

func (u *RegionUsecase) UpdateRegion(ctx context.Context, id uint, request types.RegionRequest) (types.StandardResponse[types.RegionDomain], *types.AppError) {
	region, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.RegionDomain]{},
				types.ExtendAppError("Обновляемый регион не найден", fmt.Sprintf("Регион с id '%d' для обновления не найден", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.RegionDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования региона", err, types.ErrInternal)
	}
	updates := map[string]interface{}{
		"name":        request.Name,
		"description": request.Description,
		"currency":    request.Currency,
	}
	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления региона", "Ошибка записи новых данных региона в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Имя региона уже занято"
		}
		return types.StandardResponse[types.RegionDomain]{}, appError
	}
	region.Name = request.Name
	region.Description = request.Description
	region.Currency = request.Currency
	return types.StandardResponse[types.RegionDomain]{
		Message: "Регион обновлен",
		Details: types.RegionModelToDomain(region),
	}, nil
}

func (u *RegionUsecase) GetRegionById(ctx context.Context, id uint) (types.RegionDomain, *types.AppError) {
	region, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.RegionDomain{},
				types.ExtendAppError("Регион не найден", fmt.Sprintf("Регион с id '%d' не найден", id), err, types.ErrNotFound)
		}
		return types.RegionDomain{},
			types.ExtendAppError("", "Ошибка поиска региона по id", err, types.ErrInternal)
	}
	return types.RegionModelToDomain(region), nil
}

func (u *RegionUsecase) GetRegions(ctx context.Context, filter types.RegionFilter) (types.ListResponse[types.RegionDomain], *types.AppError) {
	if filter.Size < 1 {
		filter.Size = 10
	}
	regions, err := u.repository.Gets(ctx, filter)
	if err != nil {
		return types.ListResponse[types.RegionDomain]{}, types.ExtendAppError("", "Ошибка получения регионов", err, types.ErrInternal)
	}
	pages, err := u.repository.Pages(ctx, filter)
	if err != nil {
		return types.ListResponse[types.RegionDomain]{}, types.ExtendAppError("", "Ошибка получения страниц регионов", err, types.ErrInternal)
	}
	return types.ListResponse[types.RegionDomain]{
		List: types.RegionModelsToDomains(regions),
		Pagination: types.Pagination{
			CurrentPage: filter.Page,
			TotalPages:  pages,
			Size:        filter.Size,
		},
	}, nil
}

func (u *RegionUsecase) DeleteRegion(ctx context.Context, id uint) (types.StandardResponse[string], *types.AppError) {
	_, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[string]{},
				types.ExtendAppError("Удаляемый регион не найден", fmt.Sprintf("Регион с id '%d' для удаления не найден", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка проверки существования региона", err, types.ErrInternal)
	}
	//todo Заметка. Возможно запустить транзакцию которая будет принудительно менять регионы на какие-то другие для пользователей или просто ставить region_id 0
	if err = u.repository.Delete(ctx, id); err != nil {
		return types.StandardResponse[string]{},
			dberrors.Map(err, "Ошибка удаления региона", "Ошибка удаления региона из бд")
	}
	return types.StandardResponse[string]{
		Message: "Регион удален",
		Details: "",
	}, nil
}
