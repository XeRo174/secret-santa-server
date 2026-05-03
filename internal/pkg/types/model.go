package types

import "gorm.io/gorm"

// UserModel - объект бд для работы с пользователем
type UserModel struct {
	gorm.Model
	Name      string   `gorm:"not null;default:null"`
	Email     string   //todo Вопрос. Заметка. Что является основой для пользователя Логин или Почта, является ли что-то лишним или необходимо сделать вход логин/почта + пароль; или же оставить почту как одно из средств связи сброса пароля например
	Login     string   `gorm:"not null;default:null;uniqueIndex"`
	Password  string   `gorm:"not null;default:null"`
	Role      UserRole `gorm:"default:0"`
	TGId      *uint    `gorm:"uniqueIndex"`
	SteamId   *uint    `gorm:"uniqueIndex"`
	SteamLink string
	Region    RegionModel `gorm:"foreignKey:RegionId"`
	RegionId  uint        `gorm:"default:0"`
	Wishes    string
	Members   []EventMemberModel `gorm:"foreignKey:UserId"`
}

// RegionModel - объект бд для работы с регионом
type RegionModel struct {
	gorm.Model
	Name        string `gorm:"not null;default:null;uniqueIndex:idx_region_name,where:deleted_at is NULL"`
	Description string
	Currency    string      `gorm:"not null;default:null"`
	Users       []UserModel `gorm:"foreignKey:RegionId"`
}

// EventModel - объект бд для работы с событиями
type EventModel struct {
	gorm.Model
	Name        string `gorm:"not null;default:null;uniqueIndex:idx_event_name,where:deleted_at is NULL"`
	Description string
	Status      EventStatus `gorm:"default:0;"`
	Capacity    int
	Members     []EventMemberModel     `gorm:"foreignKey:EventId"`
	RegionPairs []EventRegionPairModel `gorm:"foreignKey:EventId"`
}

// EventRegionPairModel - объект бд для работы с парами регионов события
type EventRegionPairModel struct {
	gorm.Model
	EventId          uint        `gorm:"uniqueIndex:idx_event_id_giver_id_receiver_id,WHERE:deleted_at is NULL"`
	Event            EventModel  `gorm:"foreignKey:EventId"`
	RegionGiverId    uint        `gorm:"uniqueIndex:idx_event_id_giver_id_receiver_id,WHERE:deleted_at is NULL"`
	RegionGiver      RegionModel `gorm:"foreignKey:RegionGiverId"`
	RegionReceiverId uint        `gorm:"uniqueIndex:idx_event_id_giver_id_receiver_id,WHERE:deleted_at is NULL"`
	RegionReceiver   RegionModel `gorm:"foreignKey:RegionReceiverId"`
	Budget           int
	MemberPairs      []EventMemberPairModel `gorm:"foreignKey:RegionPairId"`
}

// EventMemberModel - объект бд для работы с участниками события
type EventMemberModel struct {
	gorm.Model
	UserId        uint              `gorm:"not null;uniqueIndex:idx_event_id_user_not_handled,WHERE:deleted_at is NULL and status!=4"` // todo Заметка. 4 это статус types.EventMemberStatusHandled он обозначает, что участник полностью выполнил свою задачу и может еще раз подать заявку. Уникальность комбинации полей event_id и user_id действует для тех записей, что не удалены(deleted_at is null) и чей статус не равен 4, то есть types.EventMemberStatusHandled.
	User          UserModel         `gorm:"foreignKey:UserId"`
	EventId       uint              `gorm:"not null;uniqueIndex:idx_event_id_user_not_handled,WHERE:deleted_at is NULL and status!=4"` // todo Заметка. 4 это статус types.EventMemberStatusHandled он обозначает, что участник полностью выполнил свою задачу и может еще раз подать заявку. Уникальность комбинации полей event_id и user_id действует для тех записей, что не удалены(deleted_at is null) и чей статус не равен 4, то есть types.EventMemberStatusHandled.
	Event         EventModel        `gorm:"foreignKey:EventId"`
	Status        EventMemberStatus `gorm:"default:0"`
	Description   string
	GiverPairs    []EventMemberPairModel `gorm:"foreignKey:MemberGiverId"`
	ReceiverPairs []EventMemberPairModel `gorm:"foreignKey:MemberReceiverId"`
	//ReceiverId  uint
	//Receiver    UserModel `gorm:"foreignKey:ReceiverId"`
	//todo Заметка. Для получения внука пользователя нужно поле типа User или Member, подвязать загрузку как-то через join.
}

// EventMemberPairModel - объект бд для работы с парами участников события
type EventMemberPairModel struct {
	gorm.Model
	MemberGiverId    uint                  `gorm:"not null;uniqueIndex:idx_event_member_pair_giver_not_confirmed_or_not_compensate,WHERE:deleted_at is NULL and (status!=2 and status!=4)"`
	MemberGiver      EventMemberModel      `gorm:"foreignKey:MemberGiverId"`
	MemberReceiverId uint                  `gorm:"not null"`
	MemberReceiver   EventMemberModel      `gorm:"foreignKey:MemberReceiverId"`
	RegionPairId     uint                  `gorm:"not null"`
	RegionPair       EventRegionPairModel  `gorm:"foreignKey:RegionPairId"`
	Status           EventMemberPairStatus `gorm:"default:0"`
	Reports          []GiftReportModel     `gorm:"foreignKey:MemberPairId"`
	//todo Заметка. На пару участников надо выделять эльфа, того кто возместит подарок, значит нужно поле типа User или НовыйТип,
	// Member не подойдет, из-за возможной необходимости назначить эльфом кого-то, кто даже не участвовал в событии
}

// GiftReportModel - объект бд для работы с отчетами дарения подарок
type GiftReportModel struct {
	gorm.Model
	MemberPairId  uint                       `gorm:"not null"`
	MemberPair    EventMemberPairModel       `gorm:"foreignKey:MemberPairId"`
	GameName      string                     `gorm:"not null"`
	GiftType      MemberPairGiftReportType   `gorm:"not null"`
	GiftImagePath string                     `gorm:"not null"`
	Status        MemberPairGiftReportStatus `gorm:"not null;default:0"`
}
