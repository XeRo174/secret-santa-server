package utils

import (
	"testing"
)

func TestVanity(t *testing.T) {
	type TestUser struct {
		name     string
		link     string
		steam_id int
	}

	_ = []TestUser{
		{
			name:     "Даша",
			link:     "https://steamcommunity.com/id/dasheshka",
			steam_id: 0,
		},
		{
			name:     "Азамат",
			link:     "https://steamcommunity.com/id/tkkrrv",
			steam_id: 0,
		},
		{
			name:     "Оля",
			link:     "https://steamcommunity.com/profiles/76561198098077857/",
			steam_id: 0,
		},
		{
			name:     "Спидвагон",
			link:     "https://steamcommunity.com/id/124627837",
			steam_id: 0,
		},
		{
			name:     "Тип",
			link:     "https://steamcommunity.com/id/gorodskoytip",
			steam_id: 0,
		},
		{
			name:     "Пепе",
			link:     "https://steamcommunity.com/id/noi53",
			steam_id: 0,
		},
		{
			name:     "Авернум",
			link:     "https://steamcommunity.com/profiles/76561198022325350",
			steam_id: 0,
		},
		{
			name:     "Борман",
			link:     "https://steamcommunity.com/id/borman750/",
			steam_id: 0,
		},
		{
			name:     "Крилат",
			link:     "https://steamcommunity.com/id/astiik/",
			steam_id: 0,
		},
		{
			name:     "Серж",
			link:     "https://steamcommunity.com/profiles/76561198447488233/",
			steam_id: 0,
		},
	}
}
