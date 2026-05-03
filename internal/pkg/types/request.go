package types

// UserRegistrationRequest - объект для регистрации пользователя set GOARCH=x86_x64 && set GOOS=linux&& go build -ldflags "-s -w" -o build/secret-santa cmd/main.go
type UserRegistrationRequest struct {
	Login    string `json:"login" form:"login" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
	Name     string `json:"name" form:"name" binding:"required"`
}

// UserLoginRequest - объект для аутентификации пользователя
type UserLoginRequest struct {
	Login    string `json:"login" form:"login" binding:"required"`
	Password string `json:"password" form:"password" binding:"required"`
}

// UserUpdateProfileRequest - объект для обновления профиля пользователя
type UserUpdateProfileRequest struct {
	Name     string `json:"name" form:"name" binding:"required"`
	Wishes   string `json:"wishes" form:"wishes" binding:"required"`
	RegionId uint   `json:"region_id" form:"region_id" binding:"required"`
}

// UserUpdatePasswordRequest - объект для смены пароля пользователя
type UserUpdatePasswordRequest struct {
	OldPassword string `json:"old_password" form:"old_password" binding:"required"`
	NewPassword string `json:"new_password" form:"new_password" binding:"required"`
}

// UserTGConnecting - объект для подключения телеграмма пользователя
type UserTGConnecting struct {
	Id        int64  `json:"id" form:"id"`
	FirstName string `json:"first_name" form:"first_name"`
	LastName  string `json:"last_name" form:"last_name"`
	Username  string `json:"username" form:"username"`
	PhotoUrl  string `json:"photo_url" form:"photo_url"`
	AuthDate  int64  `json:"auth_date" form:"auth_date"`
	Hash      string `json:"hash" form:"hash"`
}

// UserSteamConnecting - объект для указания ссылки стима
type UserSteamConnecting struct {
	SteamLink string `json:"steam_link" form:"steam_link"`
}

// UserUpdateRoleRequest - объект обновления роли пользователя
type UserUpdateRoleRequest struct {
	Role int `json:"role" form:"role"`
}

// RegionRequest - объект для создания региона
type RegionRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"required"`
	Currency    string `json:"currency" binding:"required"`
}

// EventRequest - объект для работы с событием
type EventRequest struct {
	Name        string `json:"name" form:"name" binding:"required"`
	Description string `json:"description" form:"description" binding:"required"`
	Capacity    int    `json:"capacity" form:"capacity" binding:"required"`
}

// EventRegionPairRequest - пара регионов для участия
type EventRegionPairRequest struct {
	RegionGiverId    int `json:"region_giver_id" form:"region_giver_id" binding:"required"`
	RegionReceiverId int `json:"region_receiver_id" form:"region_receiver_id" binding:"required"`
	Budget           int `json:"budget" form:"budget" binding:"required"`
}

// EventMemberAllowRequest - объект одобрения или отказа участия в событии
type EventMemberAllowRequest struct {
	Allow         bool   `json:"allow" form:"allow"`
	DeclineReason string `json:"decline_reason" form:"decline_reason"`
}

// GiftReportRequest - объект отчета дарения
type GiftReportRequest struct {
	GameName string `json:"game_name" form:"game_name" binding:"required"`
	GiftType int    `json:"gift_type" form:"gift_type" binding:"required"`
}
