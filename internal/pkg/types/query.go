package types

// SortQuery - объект параметров сортировки и пагинации
type SortQuery struct {
	Page       uint   `json:"page" form:"page"`
	SortBy     string `json:"sort_by" form:"sort_by"`
	SortOrder  string `json:"sort_order" form:"sort_order"`
	Size       int    `json:"size" form:"size"`
	DeletedAt  string `json:"deleted_at" form:"deleted_at" example:"show|only|"`
	LikeSearch bool   `json:"like_search" form:"like_search"`
}

// UserFilter - объект параметров фильтрации пользователя
type UserFilter struct {
	SortQuery
	Name       string   `json:"name" query:"name" form:"name"`
	Login      string   `json:"login" query:"login" form:"login"`
	Names      []string `json:"names" query:"names" form:"names"`
	Role       *int     `json:"role" query:"role" form:"role"`
	Id         uint     `json:"id" query:"id" form:"id"`
	TGId       int64    `json:"tg_id" query:"tg_id" form:"tg_id"`
	SteamId    int64    `json:"steam_id" query:"steam_id" form:"steam_id"`
	RegionName string   `json:"region_name" query:"region_name" form:"region_name"`
	RegionId   uint     `json:"region_id" query:"region_id" form:"region_id"`
}

// RegionFilter - объект параметров фильтрации регионов
type RegionFilter struct {
	SortQuery
	Id   uint   `json:"id" query:"id" form:"id"`
	Name string `json:"name" query:"name" form:"name"`
}

// EventFilter - объект параметров фильтрации события
type EventFilter struct {
	SortQuery
	Id       uint   `json:"id" query:"id" form:"id"`
	Name     string `json:"name" query:"name" form:"name"`
	Status   int    `json:"status" query:"status" form:"status"`
	Capacity int    `json:"capacity" query:"capacity" form:"capacity"`
}
