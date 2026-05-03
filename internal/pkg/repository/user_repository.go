package repository

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"math"
	"secret-santa/internal/pkg/types"
)

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(database *gorm.DB) *UserRepository {
	return &UserRepository{
		db: database,
	}
}

func (r *UserRepository) Create(ctx context.Context, user types.UserModel) (types.UserModel, error) {
	return user, r.db.WithContext(ctx).Create(&user).Error
}

func (r *UserRepository) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.UserModel{}).Where("id=?", id).Updates(updates).Error
}

func (r *UserRepository) GetById(ctx context.Context, id uint, deletedAt string) (types.UserModel, error) {
	var user types.UserModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableUser)
	query = handleUserPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.id=?", types.TableUser), id).First(&user).Error
	return user, err
}

func (r *UserRepository) GetByTGId(ctx context.Context, tgId uint, deletedAt string) (types.UserModel, error) {
	var user types.UserModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableUser)
	query = handleUserPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.tg_id=?", types.TableUser), tgId).First(&user).Error
	return user, err
}

func (r *UserRepository) GetBySteamId(ctx context.Context, steamId uint, deletedAt string) (types.UserModel, error) {
	var user types.UserModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableUser)
	query = handleUserPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.steam_id=?", types.TableUser), steamId).First(&user).Error
	return user, err
}

func (r *UserRepository) GetByLogin(ctx context.Context, login, deletedAt string) (types.UserModel, error) {
	var user types.UserModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableUser)
	query = handleUserPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.login=?", types.TableUser), login).First(&user).Error
	return user, err
}

func (r *UserRepository) Gets(ctx context.Context, filter types.UserFilter) ([]types.UserModel, error) {
	var users []types.UserModel
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableUser)
	query = handleUserPreload(query, filter.DeletedAt)
	query = handleUserFilters(query, filter)
	if filter.SortBy != "" && (filter.SortOrder == "asc" || filter.SortOrder == "desc") {
		switch filter.SortBy {
		case "name", "id":
			query = query.Order(fmt.Sprintf("%s.%s %s", types.TableUser, filter.SortBy, filter.SortOrder))
		default:
			query = query.Order(fmt.Sprintf("%s.id %s", types.TableUser, filter.SortOrder))
		}
	}
	query = setPagination(query, filter.Size, filter.Page)
	query = query.Group(fmt.Sprintf("%s.id", types.TableUser))
	err := query.Find(&users).Error
	return users, err
}

func (r *UserRepository) Pages(ctx context.Context, filter types.UserFilter) (float64, error) {
	var count int64
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx).Model(types.UserModel{}), types.TableUser)
	query = handleUserFilters(query, filter)
	err := query.Count(&count).Error
	return math.Ceil(float64(count) / float64(filter.Size)), err
}

func handleUserPreload(query *gorm.DB, deletedAt string) *gorm.DB {
	scope := NewDeletedAtScope(deletedAt)
	preloadCondition := scope.Preload()

	query = query.Preload("Region", preloadCondition).
		Preload("Members", preloadCondition).
		Preload("Members.User", preloadCondition).
		Preload("Members.Event", preloadCondition).
		Preload("Members.GiverPairs", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver.User", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver.User.Region", preloadCondition)
	return query
}

func handleUserFilters(query *gorm.DB, filter types.UserFilter) *gorm.DB {
	scope := NewDeletedAtScope(filter.DeletedAt)
	if filter.Id > 0 {
		query = query.Where(fmt.Sprintf("%s.id=?", types.TableUser), filter.Id)
	}
	if filter.TGId > 0 {
		query = query.Where(fmt.Sprintf("%s.tg_id=?", types.TableUser), filter.TGId)
	}
	if filter.SteamId > 0 {
		query = query.Where(fmt.Sprintf("%s.steam_id=?", types.TableUser), filter.SteamId)
	}
	if filter.Login != "" {
		condition, value := wrapCondition(filter.LikeSearch, filter.Login)
		query = query.Where(fmt.Sprintf("%s.login %s", types.TableUser, condition), value)
	}
	if filter.Name != "" {
		condition, value := wrapCondition(filter.LikeSearch, filter.Name)
		query = query.Where(fmt.Sprintf("%s.name %s", types.TableUser, condition), value)
	}
	if len(filter.Names) > 0 {
		query = query.Where(fmt.Sprintf("%s.name in (?)", types.TableUser), filter.Names)
	}
	if filter.Role != nil {
		query = query.Where(fmt.Sprintf("%s.role=?", types.TableUser), filter.Role)
	}
	//Подключение таблицы регионов, если требуется сортировка по имени региона или фильтр
	if filter.RegionName != "" || filter.SortBy == "region_name" {
		query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.id = %s.region_id %s",
			types.TableRegion, types.TableRegion, types.TableUser, scope.Join(types.TableRegion)))
	}
	if filter.RegionId > 0 {
		query = query.Where(fmt.Sprintf("%s.region_id=?", types.TableUser), filter.RegionId)
	}
	if filter.RegionName != "" {
		condition, value := wrapCondition(filter.LikeSearch, filter.RegionName)
		query = query.Where(fmt.Sprintf("%s.name %s", types.TableRegion, condition), value)
	}

	// Подключение таблицы участников
	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.user_id = %s.id %s",
	//	types.TableEventMember, types.TableEventMember, types.TableUser, scope.Join(types.TableEventMember)))

	return query
}
