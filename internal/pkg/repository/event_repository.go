package repository

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"math"
	"secret-santa/internal/pkg/types"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{
		db: db,
	}
}

func (r *EventRepository) Create(ctx context.Context, event types.EventModel) (types.EventModel, error) {
	return event, r.db.WithContext(ctx).Create(&event).Error
}

func (r *EventRepository) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.EventModel{}).Where("id = ?", id).Updates(updates).Error
}

func (r *EventRepository) GetById(ctx context.Context, id uint, deletedAt string) (types.EventModel, error) {
	var event types.EventModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableEvent)
	query = handleEventPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.id=?", types.TableEvent), id).First(&event).Error
	return event, err
}

func (r *EventRepository) GetByName(ctx context.Context, name, deletedAt string) (types.EventModel, error) {
	var event types.EventModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableEvent)
	query = handleEventPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.name=?", types.TableEvent), name).First(&event).Error
	return event, err
}

func (r *EventRepository) GetActive(ctx context.Context, deletedAt string) (types.EventModel, error) {
	var event types.EventModel
	scope := NewDeletedAtScope(deletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableEvent)
	query = handleEventPreload(query, deletedAt)
	err := query.Where(fmt.Sprintf("%s.status in (?)", types.TableEvent),
		[]types.EventStatus{types.EventStatusRegistration, types.EventStatusProcessing, types.EventStatusStarted}).First(&event).Error
	return event, err
}

func (r *EventRepository) Gets(ctx context.Context, filter types.EventFilter) ([]types.EventModel, error) {
	var events []types.EventModel
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx), types.TableEvent)
	query = handleEventPreload(query, filter.DeletedAt)
	query = handleEventFilters(query, filter)
	if filter.SortBy != "" && (filter.SortOrder == "asc" || filter.SortOrder == "desc") {
		switch filter.SortBy {
		case "name", "id":
			query = query.Order(fmt.Sprintf("%s.%s %s", types.TableEvent, filter.SortBy, filter.SortOrder))
		default:
			query = query.Order(fmt.Sprintf("%s.id %s", types.TableEvent, filter.SortOrder))
		}
	}
	query = setPagination(query, filter.Size, filter.Page)
	query = query.Group(fmt.Sprintf("%s.id", types.TableEvent))
	err := query.Find(&events).Error
	return events, err
}

func (r *EventRepository) Pages(ctx context.Context, filter types.EventFilter) (float64, error) {
	var count int64
	scope := NewDeletedAtScope(filter.DeletedAt)
	query := scope.Apply(r.db.WithContext(ctx).Model(&types.EventModel{}), types.TableEvent)
	query = handleEventFilters(query, filter)
	err := query.Count(&count).Error
	return math.Ceil(float64(count) / float64(filter.Size)), err
}

func (r *EventRepository) Delete(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&types.EventModel{}, id).Error

}

// Region pairs

func (r *EventRepository) GetRegionPairById(ctx context.Context, id uint) (types.EventRegionPairModel, error) {
	var regionPair types.EventRegionPairModel
	query := r.db.WithContext(ctx)
	query = query.Preload("MemberPairs") //todo Заметка. Нужно ли прописывать дальнейшие preload, чтобы захватывать участников региона, подобные данные кажутся избытком
	err := query.Where("id=?", id).First(&regionPair).Error
	return regionPair, err
}

func (r *EventRepository) CreateRegionPair(ctx context.Context, regionPair types.EventRegionPairModel) (types.EventRegionPairModel, error) {
	return regionPair, r.db.WithContext(ctx).Create(&regionPair).Error
}

func (r *EventRepository) UpdateRegionPair(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.EventRegionPairModel{}).Where("id=?", id).Updates(updates).Error
}

func (r *EventRepository) DeleteRegionPair(ctx context.Context, id uint) error {
	return r.db.WithContext(ctx).Delete(&types.EventRegionPairModel{}, id).Error
}

// Member UserPairs

func (r *EventRepository) CreateMemberPair(ctx context.Context, memberPair types.EventMemberPairModel) error {
	return r.db.WithContext(ctx).Create(&memberPair).Error
}

func (r *EventRepository) CreateMemberPairs(ctx context.Context, memberPairs []types.EventMemberPairModel) error {
	return r.db.WithContext(ctx).Create(&memberPairs).Error
}

func (r *EventRepository) UpdateMemberPair(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.EventMemberPairModel{}).Where("id=?", id).Updates(updates).Error
}

func (r *EventRepository) GetMemberPairById(ctx context.Context, id uint) (types.EventMemberPairModel, error) {
	var memberPair types.EventMemberPairModel
	query := r.db.WithContext(ctx)
	query = query.Preload("MemberReceiver").Preload("MemberGiver")
	err := query.Where("id=?", id).First(&memberPair).Error
	return memberPair, err
}

func (r *EventRepository) DeleteMemberPair(ctx context.Context, memberPairId uint) error {
	return r.db.WithContext(ctx).Delete(&types.EventMemberPairModel{}, memberPairId).Error
}

func (r *EventRepository) DeleteMemberPairs(ctx context.Context, memberPairs []types.EventMemberPairModel) error {
	return r.db.WithContext(ctx).Delete(&memberPairs).Error
}

func (r *EventRepository) MemberPairTransaction(ctx context.Context, event types.EventModel, memberPairs []types.EventMemberPairModel) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		defer panicRecover(tx)

		var oldMemberPairs []types.EventMemberPairModel
		for _, regionPair := range event.RegionPairs {
			oldMemberPairs = append(oldMemberPairs, regionPair.MemberPairs...)
		}
		if len(oldMemberPairs) > 0 {
			// Собираем ID явно
			ids := make([]uint, 0, len(oldMemberPairs))
			for _, p := range oldMemberPairs {
				ids = append(ids, p.ID)
			}

			err := tx.Unscoped().Where("id IN ?", ids).Delete(&types.EventMemberPairModel{}).Error
			if err != nil {
				return err
			}
		}
		return tx.Create(&memberPairs).Error
	})
}

func handleEventPreload(query *gorm.DB, deletedAt string) *gorm.DB {
	scope := NewDeletedAtScope(deletedAt)
	preloadCondition := scope.Preload()
	query = query.Preload("Members", preloadCondition).
		Preload("Members.User", preloadCondition).
		Preload("Members.User.Region", preloadCondition).
		Preload("Members.GiverPairs", preloadCondition).
		Preload("Members.GiverPairs.RegionPair", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver.User", preloadCondition).
		Preload("Members.GiverPairs.MemberReceiver.User.Region", preloadCondition).
		Preload("Members.GiverPairs.MemberGiver", preloadCondition).
		Preload("Members.GiverPairs.MemberGiver.User", preloadCondition).
		Preload("Members.GiverPairs.MemberGiver.User.Region", preloadCondition).
		Preload("Members.GiverPairs.Reports", preloadCondition).
		Preload("Members.ReceiverPairs", preloadCondition).
		Preload("Members.ReceiverPairs.Reports", preloadCondition).
		Preload("RegionPairs", preloadCondition).
		Preload("RegionPairs.RegionGiver", preloadCondition).
		Preload("RegionPairs.RegionReceiver", preloadCondition).
		Preload("RegionPairs.MemberPairs", preloadCondition).
		Preload("RegionPairs.MemberPairs.Reports", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberGiver", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberGiver.User", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberGiver.User.Region", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberReceiver", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberReceiver.User", preloadCondition).
		Preload("RegionPairs.MemberPairs.MemberReceiver.User.Region", preloadCondition)
	return query
}

func handleEventFilters(query *gorm.DB, filter types.EventFilter) *gorm.DB {

	//scope := NewDeletedAtScope(filter.DeletedAt)

	if filter.Id > 0 {
		query = query.Where(fmt.Sprintf("%s.id=?", types.TableEvent), filter.Id)
	}
	if filter.Name != "" {
		condition, value := wrapCondition(filter.LikeSearch, filter.Name)
		query = query.Where(fmt.Sprintf("%s.name %s", types.TableEvent, condition), value)
	}
	if filter.Status > 0 {
		query = query.Where(fmt.Sprintf("%s.status=?", types.TableEvent), filter.Status)
	}
	if filter.Capacity > 0 {
		query = query.Where(fmt.Sprintf("%s.capacity=?", types.TableEvent), filter.Capacity)
	}

	////Подключение таблицы участников
	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.event_id = %s.id %s",
	//	types.TableEventMember, types.TableEventMember, types.TableEvent, scope.Join(types.TableEventMember)))

	////Подключение таблицы пользователей, через таблицу пользователей
	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.id = %s.user_id %s",
	//	types.TableUser, types.TableUser, types.TableEventMember, scope.Join(types.TableUser)))

	////Подключение таблицы пар регионов
	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.event_id = %s.id %s",
	//	types.TableEventRegionPair, types.TableEventRegionPair, types.TableEvent, scope.Join(types.TableEventRegionPair)))

	////Подключение таблицы пар участников через таблицу пар регионов
	//query = query.Joins(fmt.Sprintf("LEFT JOIN %s on %s.region_pair_id = %s.id %s",
	//	types.TableEventMemberPair, types.TableEventMemberPair, types.TableEventRegionPair, scope.Join(types.TableEventMemberPair)))

	return query
}
