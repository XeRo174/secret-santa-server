package types

// RegionDomain - объект возврата региона
// ОК
type RegionDomain struct {
	Id          uint   `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	Currency    string `json:"currency"`
}

// Объекты пользователя

// -------------------------

// UserDomain - объект возврата минимальных данных пользователя. Используем в таблицах
type UserDomain struct {
	Id        uint         `json:"id"`
	Name      string       `json:"name"`
	Region    RegionDomain `json:"region"`
	SteamLink string       `json:"steam_link"`
	Wishes    string       `json:"wishes"`
	Telegram  bool         `json:"telegram"`
	Role      int          `json:"role"`
	RoleLabel string       `json:"role_label"`
}

// UserSelfDomain - объект возврата личных данных пользователя
type UserSelfDomain struct {
	UserDomain `json:",inline"`
	Email      string `json:"email"`
	Login      string `json:"login"`
}

// UserStaffDomain - объект возврата стандартных данных пользователя
type UserStaffDomain struct {
	UserDomain `json:",inline"`
	//todo Вопрос. Передавать ли TgID, чтобы можно было создать ссылку вида tg://user?id=user.tg_id ?
}

// UserGrandDomain - объект возврата базовой информации о внуке для Санты
type UserGrandDomain struct {
	//Id          uint         `json:"id"`
	SteamLink   string       `json:"steam_link"`
	Wishes      string       `json:"wishes"`
	Region      RegionDomain `json:"region"`
	Status      int          `json:"status"`
	StatusLabel string       `json:"status_label"`
}

// UserSantaDomain - объект возврата информации для Санты
type UserSantaDomain struct {
	EventId        uint                  `json:"event_id"`
	User           UserDomain            `json:"user"`
	Participations []ParticipationDomain `json:"participations"`
}

// ParticipationDomain - объект возврата информации об участии, сведений участника, связанных данных
type ParticipationDomain struct {
	Member    EventMemberShortDomain `json:"member"`
	Grand     UserGrandDomain        `json:"grand"`
	SantaPair SantaPairDomain        `json:"santa_pair"`
	GrandPair GrandPairDomain        `json:"grand_pair"`
}

// Объекты события

// -------------------------

// EventShortDomain - объект минимальной информации о событии. Используем в таблицах, нет вложенности вообще
type EventShortDomain struct {
	Id           uint   `json:"id"`
	Name         string `json:"name"`
	Description  string `json:"description"`
	Capacity     int    `json:"capacity"`
	Status       int    `json:"status"`
	StatusLabel  string `json:"status_label"`
	MembersCount int    `json:"members_count"`
}

// EventPublicDomain - объект возврата публичной информации о событии
type EventPublicDomain struct {
	EventShortDomain `json:",inline"`              //Минимальная информация о событии
	RegionPairs      []EventRegionPairPublicDomain `json:"region_pairs"` //Публичная информация о составленных парах регионов для события
}

// EventDomain - объект возврата события. Обычное использование
type EventDomain struct {
	EventShortDomain `json:",inline"`        //Минимальная информация о событии
	Members          []EventMemberDomain     `json:"members"`      //Все участники события
	RegionPairs      []EventRegionPairDomain `json:"region_pairs"` //Полная информация о составленных парах регионов, включая пары участников зависящих от пары региона
}

// Объекты пар регионов события

// -------------------------

// EventRegionPairPublicDomain - объект возврата публичной информации о парах регионов.
type EventRegionPairPublicDomain struct {
	Id             uint         `json:"id"`
	RegionGiver    RegionDomain `json:"region_giver"`
	RegionReceiver RegionDomain `json:"region_receiver"`
	Budget         int          `json:"budget"`
}

// EventRegionPairDomain - объект возврата пар регионов события
type EventRegionPairDomain struct {
	EventRegionPairPublicDomain `json:",inline"`        //Публичная информация о паре регионов
	MemberPair                  []EventMemberPairDomain `json:"member_pairs"` // Пары участников этой пары регионов
}

// Объекты участников события

// -------------------------

// EventMemberShortDomain - объект возврата базовой информации об участнике
type EventMemberShortDomain struct {
	Id          uint   `json:"id"`
	Description string `json:"description"`
	Status      int    `json:"status"`
	StatusLabel string `json:"status_label"`
}

// EventMemberDomain - объект возврата участника события
type EventMemberDomain struct {
	EventMemberShortDomain `json:",inline"`
	User                   UserDomain `json:"user"`
}

// Пары участников

// -------------------------

// EventMemberInPairDomain - объект возврата участника события внутри пары участников
type EventMemberInPairDomain struct {
	Id          uint         `json:"id"`
	UserId      uint         `json:"user_id"`
	UserName    string       `json:"user_name"`
	Region      RegionDomain `json:"region"`
	Status      int          `json:"status"`
	StatusLabel string       `json:"status_label"`
}

// EventMemberPairDomain - объект возврата пар участников события
type EventMemberPairDomain struct {
	Id             uint                    `json:"id"`
	MemberGiver    EventMemberInPairDomain `json:"member_giver"`
	MemberReceiver EventMemberInPairDomain `json:"member_receiver"`
	Status         int                     `json:"status"`
	StatusLabel    string                  `json:"status_label"`
	Reports        []GiftReportDomain      `json:"reports"`
}

// SantaPairDomain - объект возврата информации о паре Санты
type SantaPairDomain struct {
	Id          uint               `json:"id"`
	StatusLabel string             `json:"status_label"`
	Status      int                `json:"status"`
	Budget      int                `json:"budget"`
	Reports     []GiftReportDomain `json:"reports"`
}

// GrandPairDomain - объект возврата информации о паре внука
type GrandPairDomain struct {
	Id          uint                `json:"id"`
	Status      int                 `json:"status"`
	StatusLabel string              `json:"status_label"`
	Reports     []GrandReportDomain `json:"reports"`
}

// ReceiverPairDomain - объект возврата информации о твоем Санте
type ReceiverPairDomain struct {
	Id          uint               `json:"id"`
	Status      int                `json:"status"`
	StatusLabel string             `json:"status_label"`
	Reports     []GiftReportDomain `json:"reports"`
}

// -------------------------

// GiftReportDomain - объект возврата отчета дарения
type GiftReportDomain struct {
	Id            uint   `json:"id"`
	GameName      string `json:"game_name"`
	GiftType      int    `json:"gift_type"`
	GiftTypeLabel string `json:"gift_type_label"`
	GiftImagePath string `json:"gift_image_path"`
	Status        int    `json:"status"`
	StatusLabel   string `json:"status_label"`
}

// GrandReportDomain - объект возврата отчета дарения для отображения внуку
type GrandReportDomain struct {
	Id            uint   `json:"id"`
	GiftType      int    `json:"gift_type"`
	GiftTypeLabel string `json:"gift_type_label"`
	Status        int    `json:"status"`
	StatusLabel   string `json:"status_label"`
}
