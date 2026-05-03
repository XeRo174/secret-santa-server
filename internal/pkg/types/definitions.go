package types

import "fmt"

// StaticParams - статичные параметры которые потребуются позже
type StaticParams struct {
	TGBotToken           string // Токен бота
	SteamApiToken        string // Токен разработчика steam
	GiftReportImagesPath string
}

// SteamResolveVanityURL - адрес апи steam для получения steam id по ссылке пользователя
const SteamResolveVanityURL = "https://api.steampowered.com/ISteamUser/ResolveVanityURL/v1"

const SteamCommunityProfiles = "https://steamcommunity.com/profiles/"
const SteamCommunityId = "https://steamcommunity.com/id/"

// ConfigDefaultPath - путь до файла конфига
const ConfigDefaultPath = ".env"

// Имена таблиц
const (
	TableRegion          = "region_models"
	TableUser            = "user_models"
	TableEvent           = "event_models"
	TableEventRegionPair = "event_region_pair_models"
	TableEventMember     = "event_member_models"
	TableEventMemberPair = "event_member_pair_models"
	TableGiftReport      = "gift_report_models"
)

// Стандартные фразы для отслеживания
const (
	DebugExistingCheck = "Ошибка проверки существования объекта"
	DebugNotUnique     = "Запись не уникальная"
)

func DebugConcat(object, debug string) string {
	return fmt.Sprintf("%s-%s", object, debug)
}
