package types

type UserRole int
type EventStatus int
type EventMemberStatus int
type EventMemberPairStatus int
type MemberPairGiftReportStatus int
type MemberPairGiftReportType int

const (
	UserRoleStandard UserRole = iota
	UserRoleElf
	UserRoleAdmin
)

const (
	EventStatusCreated EventStatus = iota
	EventStatusRegistration
	EventStatusProcessing
	EventStatusStarted
	EventStatusStopped
)

const (
	EventMemberStatusCandidate EventMemberStatus = iota
	EventMemberStatusConfirmed
	EventMemberStatusDeclined
	EventMemberStatusReserve
	EventMemberStatusHandled
	EventMemberStatusGrinch
	EventMemberStatusRepeated
)

const (
	EventMemberPairStatusAwait EventMemberPairStatus = iota
	EventMemberPairStatusReported
	EventMemberPairStatusConfirmed
	EventMemberPairStatusBooked
	EventMemberPairStatusCompensate
)

const (
	MemberPairGiftReportStatusSend MemberPairGiftReportStatus = iota
	MemberPairGiftReportStatusApproved
)

const (
	MemberPairGiftReportTypeSteamGift MemberPairGiftReportType = iota
	MemberPairGiftReportTypeKey
	MemberPairGiftReportTypeAnotherPlatform
)

func (u UserRole) String() string {
	switch u {
	case UserRoleStandard:
		return "Обычный пользователь"
	case UserRoleElf:
		return "Эльф"
	case UserRoleAdmin:
		return "Админ"
	default:
		return "Не указан"
	}
}

func (e EventStatus) String() string {
	switch e {
	case EventStatusCreated:
		return "Событие создано"
	case EventStatusRegistration:
		return "Открыта регистрация"
	case EventStatusProcessing:
		return "Обработка заявок"
	case EventStatusStarted:
		return "Событие запущено"
	case EventStatusStopped:
		return "Событие завершено"
	default:
		return "Не указан"
	}
}

func (e EventMemberStatus) String() string {
	switch e {
	case EventMemberStatusCandidate:
		return "Кандидат на участие"
	case EventMemberStatusConfirmed:
		return "Подтвержденный участник"
	case EventMemberStatusDeclined:
		return "В участии отказано"
	case EventMemberStatusReserve:
		return "Участник в запасе"
	case EventMemberStatusHandled:
		return "Участник обработан"
	case EventMemberStatusGrinch:
		return "Участник Гринч"
	case EventMemberStatusRepeated:
		return "Повторный Санта"
	default:
		return "Не указан"
	}
}

func (e EventMemberPairStatus) String() string {
	switch e {
	case EventMemberPairStatusAwait:
		return "Ожидает"
	case EventMemberPairStatusReported:
		return "Отправлен"
	case EventMemberPairStatusConfirmed:
		return "Подтвержден"
	case EventMemberPairStatusBooked:
		return "Забронирован"
	case EventMemberPairStatusCompensate:
		return "Возмещен"
	default:
		return "Не указан"
	}
}

func (e MemberPairGiftReportStatus) String() string {
	switch e {
	case MemberPairGiftReportStatusSend:
		return "Отчет отправлен"
	case MemberPairGiftReportStatusApproved:
		return "Отчет подтвержден"
	default:
		return "Не указан"
	}
}

func (e MemberPairGiftReportType) String() string {
	switch e {
	case MemberPairGiftReportTypeSteamGift:
		return "Подарок в Steam"
	case MemberPairGiftReportTypeKey:
		return "Ключ"
	case MemberPairGiftReportTypeAnotherPlatform:
		return "Через стороннюю площадку"
	default:
		return "Не указан"
	}
}

func AllUserRoles() []UserRole {
	return []UserRole{UserRoleStandard, UserRoleElf, UserRoleAdmin}
}

func AllEventStatus() []EventStatus {
	return []EventStatus{EventStatusCreated, EventStatusRegistration, EventStatusProcessing, EventStatusStarted, EventStatusStopped}
}

func AllEventMemberStatus() []EventMemberStatus {
	return []EventMemberStatus{EventMemberStatusCandidate, EventMemberStatusConfirmed, EventMemberStatusDeclined, EventMemberStatusReserve, EventMemberStatusHandled, EventMemberStatusGrinch, EventMemberStatusRepeated}
}

func AllEventMemberPairStatus() []EventMemberPairStatus {
	return []EventMemberPairStatus{EventMemberPairStatusAwait, EventMemberPairStatusReported, EventMemberPairStatusConfirmed, EventMemberPairStatusBooked, EventMemberPairStatusCompensate}
}

func AllMemberPairGiftReportStatus() []MemberPairGiftReportStatus {
	return []MemberPairGiftReportStatus{MemberPairGiftReportStatusSend, MemberPairGiftReportStatusApproved}
}

func AllMemberPairGiftReportType() []MemberPairGiftReportType {
	return []MemberPairGiftReportType{MemberPairGiftReportTypeSteamGift, MemberPairGiftReportTypeKey, MemberPairGiftReportTypeAnotherPlatform}
}
