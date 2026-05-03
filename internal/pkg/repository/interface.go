package repository

import (
	"context"
	"secret-santa/internal/pkg/types"
)

type RegionRepositoryI interface {
	Create(ctx context.Context, region types.RegionModel) (types.RegionModel, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	GetById(ctx context.Context, id uint, deletedAt string) (types.RegionModel, error)
	GetByName(ctx context.Context, name, deletedAt string) (types.RegionModel, error)
	Gets(ctx context.Context, filter types.RegionFilter) ([]types.RegionModel, error)
	Pages(ctx context.Context, filter types.RegionFilter) (float64, error)
	Delete(ctx context.Context, id uint) error
}

type UserRepositoryI interface {
	Create(ctx context.Context, user types.UserModel) (types.UserModel, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	GetById(ctx context.Context, id uint, deletedAt string) (types.UserModel, error)
	GetByTGId(ctx context.Context, tgId uint, deletedAt string) (types.UserModel, error)
	GetBySteamId(ctx context.Context, steamId uint, deletedAt string) (types.UserModel, error)
	GetByLogin(ctx context.Context, login, deletedAt string) (types.UserModel, error)
	Gets(ctx context.Context, filter types.UserFilter) ([]types.UserModel, error)
	Pages(ctx context.Context, filter types.UserFilter) (float64, error)
}

type EventRepositoryI interface {
	Create(ctx context.Context, event types.EventModel) (types.EventModel, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	GetById(ctx context.Context, id uint, deletedAt string) (types.EventModel, error)
	GetByName(ctx context.Context, name, deletedAt string) (types.EventModel, error)
	GetActive(ctx context.Context, deletedAt string) (types.EventModel, error)
	Gets(ctx context.Context, filter types.EventFilter) ([]types.EventModel, error)
	Pages(ctx context.Context, filter types.EventFilter) (float64, error)
	Delete(ctx context.Context, id uint) error

	GetRegionPairById(ctx context.Context, id uint) (types.EventRegionPairModel, error)
	CreateRegionPair(ctx context.Context, regionPair types.EventRegionPairModel) (types.EventRegionPairModel, error)
	UpdateRegionPair(ctx context.Context, id uint, updates map[string]interface{}) error
	DeleteRegionPair(ctx context.Context, id uint) error

	CreateMemberPair(ctx context.Context, memberPair types.EventMemberPairModel) error
	CreateMemberPairs(ctx context.Context, memberPairs []types.EventMemberPairModel) error
	GetMemberPairById(ctx context.Context, id uint) (types.EventMemberPairModel, error)
	UpdateMemberPair(ctx context.Context, id uint, updates map[string]interface{}) error

	DeleteMemberPair(ctx context.Context, memberPairId uint) error
	DeleteMemberPairs(ctx context.Context, memberPairs []types.EventMemberPairModel) error

	MemberPairTransaction(ctx context.Context, event types.EventModel, memberPairs []types.EventMemberPairModel) error
}

type MemberRepositoryI interface {
	Create(ctx context.Context, member types.EventMemberModel) (types.EventMemberModel, error)
	Update(ctx context.Context, id uint, updates map[string]interface{}) error
	GetById(ctx context.Context, id uint) (types.EventMemberModel, error)
	GetsByUserId(ctx context.Context, userId uint) ([]types.EventMemberModel, error)
	CreateReport(ctx context.Context, report types.GiftReportModel) (types.GiftReportModel, error)
	CreateReportTransaction(ctx context.Context, report types.GiftReportModel, memberPairId uint, updates map[string]interface{}) (types.GiftReportModel, error)
	GetReportById(ctx context.Context, id uint) (types.GiftReportModel, error)
}
