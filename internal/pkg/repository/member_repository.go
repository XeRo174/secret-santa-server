package repository

import (
	"context"
	"fmt"
	"gorm.io/gorm"
	"secret-santa/internal/pkg/types"
)

type MemberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *MemberRepository {
	return &MemberRepository{
		db: db,
	}
}

func (r *MemberRepository) Create(ctx context.Context, member types.EventMemberModel) (types.EventMemberModel, error) {
	return member, r.db.WithContext(ctx).Create(&member).Error
}

func (r *MemberRepository) Update(ctx context.Context, id uint, updates map[string]interface{}) error {
	return r.db.WithContext(ctx).Model(&types.EventMemberModel{}).Where("id=?", id).Updates(updates).Error
}

func (r *MemberRepository) GetById(ctx context.Context, id uint) (types.EventMemberModel, error) {
	var member types.EventMemberModel
	query := r.db.WithContext(ctx)
	query = handleMemberPreload(query)
	err := query.Where(fmt.Sprintf("%s.id=?", types.TableEventMember), id).First(&member).Error
	return member, err
}

func (r *MemberRepository) GetsByUserId(ctx context.Context, id uint) ([]types.EventMemberModel, error) {
	var members []types.EventMemberModel
	query := r.db.WithContext(ctx)
	query = handleMemberPreload(query)
	err := query.Where(fmt.Sprintf("%s.user_id=?", types.TableEventMember), id).Find(&members).Error
	return members, err
}

func (r *MemberRepository) CreateReport(ctx context.Context, report types.GiftReportModel) (types.GiftReportModel, error) {
	return report, r.db.WithContext(ctx).Create(&report).Error
}

func (r *MemberRepository) CreateReportTransaction(ctx context.Context, report types.GiftReportModel, memberPairId uint, updates map[string]interface{}) (types.GiftReportModel, error) {
	return report, r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		defer panicRecover(tx)
		if err := tx.Model(&types.EventMemberPairModel{}).Where("id=?", memberPairId).Updates(updates).Error; err != nil {
			return err
		}
		if err := tx.Create(&report).Error; err != nil {
			return err
		}
		return nil
	})
}

func (r *MemberRepository) GetReportById(ctx context.Context, id uint) (types.GiftReportModel, error) {
	var report types.GiftReportModel
	query := r.db.WithContext(ctx)
	query = query.Preload("MemberPair").Preload("MemberPair.MemberGiver").Preload("MemberPair.MemberGiver.User")
	err := query.Where(fmt.Sprintf("%s.id=?", types.TableGiftReport), id).First(&report).Error
	return report, err
}

func handleMemberPreload(query *gorm.DB) *gorm.DB {
	query = query.Preload("User").
		Preload("User.Region").
		Preload("Event").
		Preload("GiverPairs").
		Preload("GiverPairs.Reports").
		Preload("ReceiverPairs").
		Preload("ReceiverPairs.Reports")
	return query
}
