package repository

import (
	"fmt"
	"gorm.io/gorm"
)

type DeletedAtScope struct {
	condition string
}

func NewDeletedAtScope(deletedAt string) DeletedAtScope {
	switch deletedAt {
	case "show":
		return DeletedAtScope{""}
	case "only":
		return DeletedAtScope{"deleted_at is not null"}
	default:
		return DeletedAtScope{"deleted_at is null"}
	}
}

func (s DeletedAtScope) Apply(query *gorm.DB, table string) *gorm.DB {
	query = query.Unscoped()
	if s.condition != "" {
		query = query.Where(fmt.Sprintf("%s.%s", table, s.condition))
	}
	return query
}

func (s DeletedAtScope) Join(table string) string {
	if s.condition != "" {
		return fmt.Sprintf("AND %s.%s", table, s.condition)
	}
	return ""
}

func (s DeletedAtScope) Preload() func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		switch s.condition {
		case "deleted_at is not null":
			return db.Unscoped().Where(s.condition)
		case "":
			return db.Unscoped()
		default:
			return db.Unscoped().Where("deleted_at is null") // явно, не полагаемся на GORM
		}
	}
}

// setPagination - установить лимиты и сдвиги записей для поиска по сегментам/страницам
func setPagination(query *gorm.DB, size int, page uint) *gorm.DB {
	if size == 0 {
		size = 10
	}
	query = query.Limit(size)
	if page > 1 {
		query = query.Offset(int(page-1) * size)
	}
	return query
}

// wrapCondition - обернуть условие в точный поиск через '=?' или поиск подобных записей через 'LIKE ?'
func wrapCondition(likeSearch bool, value string) (string, string) {
	if likeSearch && value != "" {
		return "LIKE ?", "%" + value + "%"
	}
	return "=?", value
}

func panicRecover(tx *gorm.DB) {
	if r := recover(); r != nil {
		tx.Rollback()
		panic(r)
	}
}
