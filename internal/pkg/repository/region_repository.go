package repository

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"math"
	"secret-santa/internal/pkg/types"
)

type RegionRepository struct {
	db *gorm.DB
}

func NewRegionRepository(database *gorm.DB) *RegionRepository {
	return &RegionRepository{
		db: database,
	}
}

// Create - создать регион
func (r *RegionRepository) Create(ctx context.Context, region types.RegionModel) (types.RegionModel, error) {
	return region, r.db.WithContext(ctx).Create(&region).Error
}

// Update - обновить регион
func (r *RegionRepository) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.RegionModel{}).Where("id=?", id).Updates(updates).Error
}

// GetById - получить регион по его id
func (r *RegionRepository) GetById(ctx context.Context, id uint, deletedAt string) (types.RegionModel, error) {
	var Region types.RegionModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableRegion)
	query = handleRegionPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.id=?", types.TableRegion), id).First(&Region).Error
	return Region, err
}

// GetByName - получить регион по его имени
func (r *RegionRepository) GetByName(ctx context.Context, name, deletedAt string) (types.RegionModel, error) {
	var region types.RegionModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableRegion)
	query = handleRegionPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.name=?", types.TableRegion), name).First(&region).Error
	return region, err
}

// Gets - получить регионы
func (r *RegionRepository) Gets(ctx context.Context, filter types.RegionFilter) ([]types.RegionModel, error) {
	var Regions []types.RegionModel
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableRegion)
	query = handleRegionFilters(query, filter)
	if filter.SortBy != "" && (filter.SortOrder == "asc" || filter.SortOrder == "desc") {
		switch filter.SortBy {
		case "name", "id":
			query = query.Order(fmt.Sprintf("%s.%s %s", types.TableRegion, filter.SortBy, filter.SortOrder))
		default:
			query = query.Order(fmt.Sprintf("%s.id %s", types.TableRegion, filter.SortOrder))
		}
	}
	query = query.Group(fmt.Sprintf("%s.id", types.TableRegion))
	query = setPagination(query, filter.Size, filter.Page)
	err := query.Find(&Regions).Error
	return Regions, err
}

// Pages - получить количество страниц регионов
func (r *RegionRepository) Pages(ctx context.Context, filter types.RegionFilter) (float64, error) {
	var count int64
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx).Model(&types.RegionModel{}), types.TableRegion)
	query = handleRegionFilters(query, filter)
	err := query.Count(&count).Error
	return math.Ceil(float64(count) / float64(filter.Size)), err
}

// Delete - удалить регион
func (r *RegionRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&types.RegionModel{}, id).Error
}

// handleRegionPreload - подгрузить связанные данные
func handleRegionPreload(query *gorm.DB, deletedAt string) *gorm.DB {
	scope := NewDeletedAtScope(deletedAt)
	preloadCondition := scope.Preload()
	query = query.Preload("Users", preloadCondition)
	return query
}

// handleRegionFilters - обрабатывает условия запроса данных региона
func handleRegionFilters(query *gorm.DB, filter types.RegionFilter) *gorm.DB {
	//scope := NewDeletedAtScope(filter.DeletedAt)
	if filter.Id > 0 {
		query = query.Where(fmt.Sprintf("%s.id=?", types.TableRegion), filter.Id)
	}
	if filter.Name != "" {
		condition, value := wrapCondition(filter.LikeSearch, filter.Name)
		query = query.Where(fmt.Sprintf("%s.name %s", types.TableRegion, condition), value)
	}

	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.region_id = %s.id %s",
	//	types.TableUser, types.TableUser, types.TableUser, scope.Join(types.TableUser)))
	return query
}
