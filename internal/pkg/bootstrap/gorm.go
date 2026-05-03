package bootstrap

import (
	"fmt"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"log/slog"
	"secret-santa/internal/pkg/dberrors"
	"secret-santa/internal/pkg/types"
	"secret-santa/internal/pkg/utils"
)

func ConnectToDatabase(env *Variables) *gorm.DB {
	var conn *gorm.DB
	var err error

	switch env.DatabaseType {
	case "sqlite":
		conn, err = gorm.Open(sqlite.Open(env.DatabaseFile), &gorm.Config{})
	case "postgres":
		dsn := fmt.Sprintf(
			"host=%s port=%s dbname=%s user=%s password=%s sslmode=disable",
			env.DatabaseHost, env.DatabasePort, env.DatabaseName, env.DatabaseUser, env.DatabasePass,
		)
		conn, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	default:
		slog.Error("Неизвестный тип базы данных", "type", env.DatabaseType)
		panic(fmt.Sprintf("unknown database type: %s", env.DatabaseType))
	}
	if err != nil {
		slog.Error("Ошибка подключения к базе данных", "type", env.DatabaseType, "err", err)
		panic(err)
	}
	err = conn.AutoMigrate(
		&types.UserModel{},
		&types.RegionModel{},
		&types.EventModel{},
		&types.EventRegionPairModel{},
		&types.EventMemberModel{},
		&types.EventMemberPairModel{},
		&types.GiftReportModel{},
	)

	if err != nil {
		slog.Error("Ошибка миграции базы данных", "err", err)
		panic(err)
	}
	slog.Info("База данных подключена", "type", env.DatabaseType)
	return conn
}

func initAdminUser(conn *gorm.DB, name, login, pass string) {
	hash, err := utils.HashPassword(pass)
	if err != nil {
		appError := types.ExtendAppError("Ошибка инициализации стартового пользователя", "Ошибка генерация хэша пароля стартового пользователя", err, types.ErrInternal)
		panic(appError)
	}
	user := types.UserModel{
		Model: gorm.Model{
			ID: 1,
		},
		Name:     name,
		Login:    login,
		Password: hash,
		Role:     types.UserRoleAdmin,
	}
	if err = conn.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "id"}},
		DoUpdates: clause.AssignmentColumns([]string{"name", "login", "password", "role"}),
	}).Create(&user).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартового пользователя в бд")
		panic(appError)
	}
	slog.Info("Стартовый пользователь записан в базу")
}

func initBasicData(conn *gorm.DB) {
	regions := []types.RegionModel{
		{Name: "Россия", Description: "Российский регион", Currency: "Рубли"},
		{Name: "Казахстан", Description: "Казахстанский регион", Currency: "Тенге"},
		{Name: "Турция", Description: "Турецкий регион", Currency: "Лиры"},
		{Name: "СНГ", Description: "Страны СНГ", Currency: "USD"},
		{Name: "Украина", Description: "Украинский регион", Currency: "Гривны"},
	}
	if err := conn.Create(&regions).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых регионов в бд")
		panic(appError)
	}
	slog.Info("Стартовые регионы записаны")

	hash, err := utils.HashPassword("123")
	if err != nil {
		appError := types.ExtendAppError("Ошибка инициализации стартовых пользователей", "Ошибка генерация хэша пароля стартовых пользователей", err, types.ErrInternal)
		panic(appError)
	}

	// RegionId: 1=Россия, 2=Казахстан, 3=Турция, 4=СНГ, 5=Украина
	// Распределение: ~20 на регион
	users := []types.UserModel{
		// Россия (1) — 20 пользователей
		{Name: "Александр", Login: "aleksandr", Password: hash, Role: types.UserRoleAdmin, RegionId: 1, Wishes: "Книги по программированию"},
		{Name: "Михаил", Login: "mikhail", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Настольные игры"},
		{Name: "Дмитрий", Login: "dmitriy", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Кофе и чай"},
		{Name: "Сергей", Login: "sergey", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Гаджеты"},
		{Name: "Андрей", Login: "andrey", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Спортивные товары"},
		{Name: "Николай", Login: "nikolay", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Видеоигры"},
		{Name: "Артём", Login: "artem", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Наушники"},
		{Name: "Илья", Login: "ilya", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Книги"},
		{Name: "Кирилл", Login: "kirill", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Сладости"},
		{Name: "Роман", Login: "roman", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Сувениры"},
		{Name: "Виктор", Login: "viktor", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Чай"},
		{Name: "Павел", Login: "pavel", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Фильмы"},
		{Name: "Евгений", Login: "evgeniy", Password: hash, Role: types.UserRoleElf, RegionId: 1, Wishes: "Музыка"},
		{Name: "Антон", Login: "anton", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Комиксы"},
		{Name: "Степан", Login: "stepan", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Рюкзак"},
		{Name: "Фёдор", Login: "fedor", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Кружка"},
		{Name: "Олег", Login: "oleg", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Блокнот"},
		{Name: "Игорь", Login: "igor", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Подписка на стриминг"},
		{Name: "Вадим", Login: "vadim", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Зарядное устройство"},
		{Name: "Борис", Login: "boris", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Клавиатура"},

		// Казахстан (2) — 20 пользователей
		{Name: "Азамат", Login: "azamat", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Национальные сладости"},
		{Name: "Нурлан", Login: "nurlan", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Книги"},
		{Name: "Дамир", Login: "damir", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Наушники"},
		{Name: "Алибе1к", Login: "alibek", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Гаджеты"},
		{Name: "Тимур", Login: "timur", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Спорт"},
		{Name: "Руслан", Login: "ruslan", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Видеоигры"},
		{Name: "Бауржан", Login: "baurzhan", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Футбол"},
		{Name: "Ерлан", Login: "yerlan", Password: hash, Role: types.UserRoleElf, RegionId: 2, Wishes: "Чай"},
		{Name: "Жандос", Login: "zhandos", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Сувениры"},
		{Name: "Асет", Login: "aset", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Кофе"},
		{Name: "Санжар", Login: "sanzhar", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Настольные игры"},
		{Name: "Максат", Login: "maksat", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Одежда"},
		{Name: "Айбек", Login: "aybek", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Кружка"},
		{Name: "Нурсултан", Login: "nursultan", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Рюкзак"},
		{Name: "Диас", Login: "dias", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Подписка"},
		{Name: "Арман", Login: "arman", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Блокнот"},
		{Name: "Галымжан", Login: "galymzhan", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Мышь"},
		{Name: "Серик", Login: "serik", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Клавиатура"},
		{Name: "Олжас", Login: "olzhas", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Зарядка"},
		{Name: "Нурдаулет", Login: "nurdaulet", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Комиксы"},

		// Турция (3) — 20 пользователей
		{Name: "Мехмет", Login: "mehmet", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Турецкие сладости"},
		{Name: "Мустафа", Login: "mustafa", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Книги"},
		{Name: "Ахмет", Login: "ahmet", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Кофе"},
		{Name: "Хасан", Login: "hasan", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Чай"},
		{Name: "Юсуф", Login: "yusuf", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Наушники"},
		{Name: "Омер", Login: "omer", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Гаджеты"},
		{Name: "Ибрагим", Login: "ibrahim", Password: hash, Role: types.UserRoleElf, RegionId: 3, Wishes: "Спорт"},
		{Name: "Али", Login: "ali", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Видеоигры"},
		{Name: "Бурак", Login: "burak", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Настольные игры"},
		{Name: "Эмре", Login: "emre", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Сувениры"},
		{Name: "Керем", Login: "kerem", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Рюкзак"},
		{Name: "Таха", Login: "taha", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Подписка"},
		{Name: "Огюз", Login: "oguz", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Блокнот"},
		{Name: "Демир", Login: "demir", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Мышь"},
		{Name: "Джан", Login: "jan", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Клавиатура"},
		{Name: "Серхан", Login: "serhan", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Зарядка"},
		{Name: "Таркан", Login: "tarkan", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Комиксы"},
		{Name: "Угур", Login: "ugur", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Кружка"},
		{Name: "Хакан", Login: "hakan", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Одежда"},
		{Name: "Толга", Login: "tolga", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Фильмы"},

		// СНГ (4) — 20 пользователей
		{Name: "Ваган", Login: "vagan", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Книги"},
		{Name: "Гарик", Login: "garik", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Гаджеты"},
		{Name: "Ладо", Login: "lado", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Сладости"},
		{Name: "Зураб", Login: "zurab", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Чай"},
		{Name: "Торнике", Login: "tornike", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Кофе"},
		{Name: "Шота", Login: "shota", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Наушники"},
		{Name: "Давит", Login: "davit", Password: hash, Role: types.UserRoleElf, RegionId: 4, Wishes: "Спорт"},
		{Name: "Левон", Login: "levon", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Видеоигры"},
		{Name: "Армен", Login: "armen", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Настольные игры"},
		{Name: "Карен", Login: "karen", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Сувениры"},
		{Name: "Рустам", Login: "rustam", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Рюкзак"},
		{Name: "Бехзод", Login: "behzod", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Подписка"},
		{Name: "Жавлон", Login: "zhavlon", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Блокнот"},
		{Name: "Улугбек", Login: "ulugbek", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Мышь"},
		{Name: "Санжар2", Login: "sanzhar2", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Клавиатура"},
		{Name: "Фарход", Login: "farkhod", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Зарядка"},
		{Name: "Нодир", Login: "nodir", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Комиксы"},
		{Name: "Бобур", Login: "bobur", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Кружка"},
		{Name: "Хуршид", Login: "khurshid", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Одежда"},
		{Name: "Отабек", Login: "otabek", Password: hash, Role: types.UserRoleStandard, RegionId: 4, Wishes: "Фильмы"},

		// Украина (5) — 20 пользователей
		{Name: "Тарас", Login: "taras", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Книги"},
		{Name: "Богдан", Login: "bogdan", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Гаджеты"},
		{Name: "Василь", Login: "vasyl", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Сладости"},
		{Name: "Остап", Login: "ostap", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Чай"},
		{Name: "Ярослав", Login: "yaroslav", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Кофе"},
		{Name: "Мирослав", Login: "miroslav", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Наушники"},
		{Name: "Вячеслав", Login: "vyacheslav", Password: hash, Role: types.UserRoleElf, RegionId: 5, Wishes: "Спорт"},
		{Name: "Роман2", Login: "roman2", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Видеоигры"},
		{Name: "Назар", Login: "nazar", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Настольные игры"},
		{Name: "Захар", Login: "zakhar", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Сувениры"},
		{Name: "Денис", Login: "denis", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Рюкзак"},
		{Name: "Максим", Login: "maksim", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Подписка"},
		{Name: "Дмитро", Login: "dmytro", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Блокнот"},
		{Name: "Андрій", Login: "andriy", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Мышь"},
		{Name: "Олексій", Login: "oleksiy", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Клавиатура"},
		{Name: "Сергій", Login: "serhiy", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Зарядка"},
		{Name: "Михайло", Login: "mykhailo", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Комиксы"},
		{Name: "Іван", Login: "ivan", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Кружка"},
		{Name: "Петро", Login: "petro", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Одежда"},
		{Name: "Владислав", Login: "vladyslav", Password: hash, Role: types.UserRoleStandard, RegionId: 5, Wishes: "Фильмы"},
	}
	if err = conn.Create(&users).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых пользователей в бд")
		panic(appError)
	}
	slog.Info("Стартовые пользователи записаны")

	events := []types.EventModel{
		{
			Name:        "Санта лето 25",
			Description: "Летний тайный Санта 2025",
			Status:      types.EventStatusStopped,
			Capacity:    50,
		},
		{
			Name:        "Санта зима 25",
			Description: "Зимний тайный Санта 2025",
			Status:      types.EventStatusStopped,
			Capacity:    80,
		},
		{
			Name:        "Санта весна 26",
			Description: "Весенний тайный Санта 2026",
			Status:      types.EventStatusProcessing,
			Capacity:    100,
		},
		{
			Name:        "Санта лето 26",
			Description: "Летний тайный Санта 2026",
			Status:      types.EventStatusCreated,
			Capacity:    120,
		},
	}
	if err = conn.Create(&events).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых событий в бд")
		panic(appError)
	}
	slog.Info("Стартовые события записаны")

	// Полносвязный граф: каждый регион дарит во все остальные (не себе)
	// RegionId: 1=Россия, 2=Казахстан, 3=Турция, 4=СНГ, 5=Украина
	// Бюджеты отражают примерный курс: РФ=1000р, КЗ=6500т, TR=600л, СНГ=10USD, UA=500гр
	regionsPairs := []types.EventRegionPairModel{
		// Россия дарит в КЗ, Турцию, СНГ, Украину
		{EventId: events[2].ID, RegionGiverId: 1, RegionReceiverId: 2, Budget: 1000},
		{EventId: events[2].ID, RegionGiverId: 1, RegionReceiverId: 3, Budget: 1000},
		{EventId: events[2].ID, RegionGiverId: 1, RegionReceiverId: 4, Budget: 1000},
		{EventId: events[2].ID, RegionGiverId: 1, RegionReceiverId: 5, Budget: 1000},

		// КЗ дарит в РФ, Турцию, СНГ, Украину
		{EventId: events[2].ID, RegionGiverId: 2, RegionReceiverId: 1, Budget: 6500},
		{EventId: events[2].ID, RegionGiverId: 2, RegionReceiverId: 3, Budget: 6500},
		{EventId: events[2].ID, RegionGiverId: 2, RegionReceiverId: 4, Budget: 6500},
		{EventId: events[2].ID, RegionGiverId: 2, RegionReceiverId: 5, Budget: 6500},

		// Турция дарит в РФ, КЗ, СНГ, Украину
		{EventId: events[2].ID, RegionGiverId: 3, RegionReceiverId: 1, Budget: 600},
		{EventId: events[2].ID, RegionGiverId: 3, RegionReceiverId: 2, Budget: 600},
		{EventId: events[2].ID, RegionGiverId: 3, RegionReceiverId: 4, Budget: 600},
		{EventId: events[2].ID, RegionGiverId: 3, RegionReceiverId: 5, Budget: 600},

		// СНГ дарит в РФ, КЗ, Турцию, Украину
		{EventId: events[2].ID, RegionGiverId: 4, RegionReceiverId: 1, Budget: 10},
		{EventId: events[2].ID, RegionGiverId: 4, RegionReceiverId: 2, Budget: 10},
		{EventId: events[2].ID, RegionGiverId: 4, RegionReceiverId: 3, Budget: 10},
		{EventId: events[2].ID, RegionGiverId: 4, RegionReceiverId: 5, Budget: 10},

		// Украина дарит в РФ, КЗ, Турцию, СНГ
		{EventId: events[2].ID, RegionGiverId: 5, RegionReceiverId: 1, Budget: 500},
		{EventId: events[2].ID, RegionGiverId: 5, RegionReceiverId: 2, Budget: 500},
		{EventId: events[2].ID, RegionGiverId: 5, RegionReceiverId: 3, Budget: 500},
		{EventId: events[2].ID, RegionGiverId: 5, RegionReceiverId: 4, Budget: 500},
	}
	if err = conn.Create(&regionsPairs).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых пар в бд")
		panic(appError)
	}
	slog.Info("Стартовые пары регионов записаны")

	// Все 100 пользователей идут как участники события events[2]
	members := make([]types.EventMemberModel, len(users))
	for i, u := range users {
		members[i] = types.EventMemberModel{
			UserId:      u.ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		}
	}
	if err = conn.Create(&members).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых участников в бд")
		panic(appError)
	}
	slog.Info("Стартовые участники записаны")
	slog.Info("Все стартовые данные записаны")
}

func initBasicDataOld(conn *gorm.DB) {
	regions := []types.RegionModel{
		{
			Name:        "Россия",
			Description: "Российский регион",
			Currency:    "Рубли",
		},
		{
			Name:        "Казахстан",
			Description: "Казахстанский регион",
			Currency:    "Тенге",
		},
		{
			Name:        "Турция",
			Description: "Турецкий регион",
			Currency:    "Лиры",
		},
	}
	if err := conn.Create(&regions).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых регионов в бд")
		panic(appError)
	}
	slog.Info("Стартовые регионы записаны")
	hash, err := utils.HashPassword("123")
	if err != nil {
		appError := types.ExtendAppError("Ошибка инициализации стартовых пользователей", "Ошибка генерация хэша пароля стартовых пользователей", err, types.ErrInternal)
		panic(appError)
	}

	users := []types.UserModel{
		{
			Name: "Первый", Login: "first", Password: hash, Role: types.UserRoleAdmin, RegionId: 1, Wishes: "Что-то",
		},
		{
			Name: "Второй", Login: "second", Password: hash, Role: types.UserRoleElf, RegionId: 2, Wishes: "Что-то",
		},
		{
			Name: "Третий", Login: "third", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Что-то",
		},
		{
			Name: "Четвертый", Login: "fourth", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Что-то",
		},
		{
			Name: "Пятый", Login: "fifth", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Что-то",
		},
		{
			Name: "Шестой", Login: "sixth", Password: hash, Role: types.UserRoleStandard, RegionId: 2, Wishes: "Что-то",
		},
		{
			Name: "Седьмой", Login: "seventh", Password: hash, Role: types.UserRoleStandard, RegionId: 1, Wishes: "Что-то",
		},
		{
			Name: "Восьмой", Login: "eighth", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Что-то",
		},
		{
			Name: "Девятый", Login: "ninth", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Что-то",
		},
		{
			Name: "Десятый", Login: "tenth", Password: hash, Role: types.UserRoleStandard, RegionId: 3, Wishes: "Что-то",
		},
	}
	if err = conn.Create(&users).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых пользователей в бд")
		panic(appError)
	}
	slog.Info("Стартовые пользователи записаны")
	events := []types.EventModel{
		{
			Name:        "Санта лето 25",
			Description: "Летний тайный Cанта 2025",
			Status:      types.EventStatusStopped,
			Capacity:    20,
		},
		{
			Name:        "Санта зима 25",
			Description: "Зимний тайный Cанта 2025",
			Status:      types.EventStatusStopped,
			Capacity:    30,
		},
		{
			Name:        "Санта весна 26",
			Description: "Весенний тайный Cанта 2026",
			Status:      types.EventStatusRegistration,
			Capacity:    10,
		},
		{
			Name:        "Санта лето 26",
			Description: "Летний тайный Cанта 2026",
			Status:      types.EventStatusCreated,
			Capacity:    40,
		},
	}
	if err = conn.Create(&events).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых событий в бд")
		panic(appError)
	}

	slog.Info("Стартовые события записаны")

	regionsPairs := []types.EventRegionPairModel{
		{
			EventId:          events[2].ID,
			RegionGiverId:    1,
			RegionReceiverId: 1,
			Budget:           1000,
		},
		{
			EventId:          events[2].ID,
			RegionGiverId:    1,
			RegionReceiverId: 2,
			Budget:           1000,
		},
		{
			EventId:          events[2].ID,
			RegionGiverId:    2,
			RegionReceiverId: 1,
			Budget:           6500,
		},
		{
			EventId:          events[2].ID,
			RegionGiverId:    2,
			RegionReceiverId: 2,
			Budget:           6500,
		},
		{
			EventId:          events[2].ID,
			RegionGiverId:    2,
			RegionReceiverId: 3,
			Budget:           6500,
		},
		//{
		//	EventId:          events[2].ID,
		//	RegionGiverId:    3,
		//	RegionReceiverId: 3,
		//	Budget:           600,
		//},
		{
			EventId:          events[2].ID,
			RegionGiverId:    3,
			RegionReceiverId: 2,
			Budget:           600,
		},
	}
	if err = conn.Create(&regionsPairs).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых пар в бд")
		panic(appError)
	}
	slog.Info("Стартовые пары регионов записаны")

	members := []types.EventMemberModel{
		{
			UserId:      users[0].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[1].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[2].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[3].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[4].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[5].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[6].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[7].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[8].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
		{
			UserId:      users[9].ID,
			EventId:     events[2].ID,
			Status:      types.EventMemberStatusConfirmed,
			Description: "Участник принят",
		},
	}
	if err = conn.Create(&members).Error; err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи стартовых участников в бд")
		panic(appError)
	}
	slog.Info("Стартовые участники записаны")
	slog.Info("Все стартовые данные записаны")
}
