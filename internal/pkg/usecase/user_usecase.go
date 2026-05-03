package usecase

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log/slog"
	"net/http"
	"net/url"
	"secret-santa/internal/pkg/dberrors"
	"secret-santa/internal/pkg/repository"
	"secret-santa/internal/pkg/types"
	"secret-santa/internal/pkg/utils"
	"sort"
	"strconv"
	"strings"
	"time"
)

type UserUsecase struct {
	repository       repository.UserRepositoryI
	regionRepository repository.RegionRepositoryI
	params           types.StaticParams
}

func NewUserUsecase(userRepository repository.UserRepositoryI, regionRepository repository.RegionRepositoryI, params types.StaticParams) *UserUsecase {
	return &UserUsecase{
		repository:       userRepository,
		regionRepository: regionRepository,
		params:           params,
	}
}

func (u *UserUsecase) Login(ctx context.Context, request types.UserLoginRequest) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetByLogin(ctx, request.Login, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Логин или пароль неверные", fmt.Sprintf("Пользователь с логином %s не найден", request.Login), err, types.ErrBadRequest)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка поиска пользователя по логину", err, types.ErrInternal)
	}
	if !utils.CheckPasswordHash(request.Password, existingUser.Password) {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Логин или пароль неверные", "У пользователя не совпадают хэш пароля из запроса и в базе данных", err, types.ErrBadRequest)
	}
	//todo Вопрос. Если у пользователя подключен телеграм, то надо ли на этом моменте уведомлять его о входе в аккаунт, также, если мы оставляем в проекте почту, надо ли и письмо слать?
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Вход выполнен",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) TGLogin(ctx context.Context, request types.UserTGConnecting) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetByTGId(ctx, uint(request.Id), "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Телеграм не подключен", fmt.Sprintf("Пользователь с tg id %d не найден", request.Id), err, types.ErrBadRequest)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка поиска пользователя по tg id", err, types.ErrInternal)
	}
	if !u.checkTelegramAuth(request) {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Неверные данные телеграм авторизации", "Данные телеграм пользователя не совпадают с хэшем сервера телеграм", errors.New("invalid tg hash"), types.ErrBadRequest)
	}
	if time.Now().Unix()-request.AuthDate > 86400 {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Неверные данные телеграм авторизации", "Данные авторизации устарели", errors.New("tg auth date is outdated"), types.ErrBadRequest)
	}
	//todo Вопрос. Отправлять уведомление, что через его телеграм аккаунт был совершен вход на сайт?
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Вход выполнен",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) Registration(ctx context.Context, request types.UserRegistrationRequest) (types.StandardResponse[string], *types.AppError) {
	hash, err := utils.HashPassword(request.Password)
	if err != nil {
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка хеширования пароля", err, types.ErrInternal)
	}
	newUser := types.UserModel{
		Name:     request.Name,
		Login:    request.Login,
		Password: hash,
	}
	newUser, err = u.repository.Create(ctx, newUser)
	if err != nil {
		appError := dberrors.Map(err, "Ошибка регистрации пользователя", "Ошибка записи пользователя в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Логин не уникален"
		}
		return types.StandardResponse[string]{}, appError
	}
	return types.StandardResponse[string]{
		Message: "Пользователь создан",
	}, nil
}

func (u *UserUsecase) ConnectTG(ctx context.Context, userId uint, request types.UserTGConnecting) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, userId, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для подключения tg не найден", userId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	//todo Вопрос. Что если пользователь подключает телеграм во время активного события в котором принимает участие?
	// Если телеграм не был подключен, то позволить, а если он его меняет, то запретить?
	if !u.checkTelegramAuth(request) {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Неверные данные телеграм авторизации", "Данные телеграм пользователя не совпадают с хэшем сервера телеграм", errors.New("invalid tg hash"), types.ErrBadRequest)
	}
	if time.Now().Unix()-request.AuthDate > 86400 {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Неверные данные телеграм авторизации", "Данные авторизации устарели", errors.New("tg auth date is outdated"), types.ErrBadRequest)
	}
	updates := map[string]interface{}{
		"tg_id": uint(request.Id),
	}
	if err = u.repository.Update(ctx, userId, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка подключения телеграм", fmt.Sprintf("Ошибка записи телеграм данных с tg id '%d' пользователю c user id '%d' в бд", request.Id, userId))
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Телеграм аккаунт уже используется"
		}
		return types.StandardResponse[types.UserSelfDomain]{}, appError
	}
	tg := uint(request.Id)
	existingUser.TGId = &tg
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Телеграм подключен",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) RemoveTG(ctx context.Context, userId uint) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, userId, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для подключения tg не найден", userId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	//todo Вопрос. Что если пользователь подключает телеграм во время активного события в котором принимает участие?
	// Если телеграм не был подключен, то позволить, а если он его меняет, то запретить?
	inActiveEvent := false
	for _, memberInEvent := range existingUser.Members {
		if memberInEvent.Event.Status == types.EventStatusProcessing ||
			memberInEvent.Event.Status == types.EventStatusStarted {
			inActiveEvent = true
		}
	}
	if inActiveEvent {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Нельзя отвязать телеграм участвуя в активном событии", "Попытка изменит телеграм аккаунт находясь в активном событии", errors.New("tg change during event"), types.ErrBadRequest)
	}
	updates := map[string]interface{}{
		"tg_id": nil,
	}
	if err = u.repository.Update(ctx, userId, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка подключения телеграм", fmt.Sprintf("Ошибка удаления телеграм данных пользователю с user id '%d' в бд", userId))
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Телеграм аккаунт уже используется"
		}
		return types.StandardResponse[types.UserSelfDomain]{}, appError
	}
	existingUser.TGId = nil
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Телеграм подключен",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) ConnectSteam(ctx context.Context, userId uint, steamLink string) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, userId, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для подключения steam не найден", userId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	//todo Вопрос. Что если пользователь меняет steam во время активного события в котором принимает участие?
	inActiveEvent := false
	for _, memberInEvent := range existingUser.Members {
		if memberInEvent.Event.Status == types.EventStatusProcessing ||
			memberInEvent.Event.Status == types.EventStatusStarted {
			inActiveEvent = true
		}
	}
	if inActiveEvent {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Нельзя изменить steam участвуя в активном событии", "Попытка изменит steam аккаунт находясь в активном событии", errors.New("steam change during event"), types.ErrBadRequest)
	}
	var steamId uint64
	var cleanLink string
	if strings.Contains(steamLink, types.SteamCommunityProfiles) {
		parts := strings.Split(strings.Replace(steamLink, types.SteamCommunityProfiles, "", 1), "/")
		steamId, err = strconv.ParseUint(parts[0], 10, 64)
		if err != nil {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Ошибка обработки steam ссылки", "Ошибка обработки строки profiles/steamid в uint", err, types.ErrInternal)
		}
		cleanLink = fmt.Sprintf("%s%d", types.SteamCommunityProfiles, steamId)
	} else if strings.Contains(steamLink, types.SteamCommunityId) {
		parts := strings.Split(strings.Replace(steamLink, types.SteamCommunityId, "", 1), "/")
		var appError *types.AppError
		steamId, appError = u.steamRequest(parts[0])
		if appError != nil {
			return types.StandardResponse[types.UserSelfDomain]{}, appError
		}
		cleanLink = fmt.Sprintf("%s%s", types.SteamCommunityId, parts[0])
	} else if steamLink != "" {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError(fmt.Sprintf("Неверный формат ссылки, укажите так '%sid', так '%sid' или оставьте пустым чтобы отвязать steam", types.SteamCommunityId, types.SteamCommunityProfiles),
				"Пользователь указал неверный формат steam ссылки", errors.New("steam link not validate"), types.ErrBadRequest)
	} else {
		steamId = 0
		cleanLink = ""
	}
	updates := map[string]interface{}{
		"steam_link": cleanLink,
	}
	if steamId == 0 {
		updates["steam_id"] = nil
	} else {
		updates["steam_id"] = uint(steamId)
	}

	if err = u.repository.Update(ctx, userId, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления записи steam аккаунта ", fmt.Sprintf("Ошибка записи steam данных с steam id '%d' пользователю в бд", steamId))
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Steam запись повторяется"
		}
		return types.StandardResponse[types.UserSelfDomain]{}, appError
	}
	steam := uint(steamId)
	existingUser.SteamLink = cleanLink
	existingUser.SteamId = &steam
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Запись Steam изменена",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) UpdateUserProfile(ctx context.Context, id uint, request types.UserUpdateProfileRequest) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Обновляемый пользователь не найден", fmt.Sprintf("Пользователь с id '%d' для обновления профиля не найден", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	if request.RegionId == 0 {
		request.RegionId = existingUser.RegionId
	}
	if _, err = u.regionRepository.GetById(ctx, request.RegionId, ""); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Выбранный регион не найден", fmt.Sprintf("Регион с id '%d' не найден для обновления профиля пользователя", id), err, types.ErrBadRequest)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования региона для обновления профиля пользователя", err, types.ErrInternal)
	}
	existingUser.Name = request.Name
	inActiveEvent := false
	// todo Вопрос. Если будет проводиться только одно событие, то перебирать массив нет нужды, надо брать последний элемент и проверять его
	for _, memberInEvent := range existingUser.Members {
		if memberInEvent.Event.Status == types.EventStatusProcessing ||
			memberInEvent.Event.Status == types.EventStatusStarted {
			inActiveEvent = true
		}
	}
	message := "Профиль пользователь обновлен"
	if inActiveEvent {
		message = "Обновлено только имя. Регион и пожелания нельзя изменять во время активного события"
	} else {
		existingUser.Wishes = request.Wishes
		existingUser.RegionId = request.RegionId
	}
	updates := map[string]interface{}{
		"name":      request.Name,
		"wishes":    existingUser.Wishes,
		"region_id": existingUser.RegionId,
	}
	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления профиля", "Ошибка записи новых данных профиля пользователя в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Конфликт данных"
		}
		return types.StandardResponse[types.UserSelfDomain]{}, appError
	}
	return types.StandardResponse[types.UserSelfDomain]{
		Message: message,
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) UpdateUserPassword(ctx context.Context, id uint, request types.UserUpdatePasswordRequest) (types.StandardResponse[types.UserSelfDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserSelfDomain]{},
				types.ExtendAppError("Обновляемый пользователь не найден", fmt.Sprintf("Пользователь с id '%d' для обновления пароля не найден", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}

	if !utils.CheckPasswordHash(request.OldPassword, existingUser.Password) {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("Пароль не подтвержден", "Старый пароль пользователя из запроса не совпадает с хэшем в базе данных", err, types.ErrBadRequest)
	}
	newHash, err := utils.HashPassword(request.NewPassword)
	if err != nil {
		return types.StandardResponse[types.UserSelfDomain]{},
			types.ExtendAppError("", "Ошибка генерации хэша нового пароля пользователя", err, types.ErrInternal)
	}
	updates := map[string]interface{}{
		"password": newHash,
	}
	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления пароля", "Ошибка записи нового пароля пользователя в бд")
		return types.StandardResponse[types.UserSelfDomain]{}, appError
	}
	//todo Вопрос. Нужно ли сообщать пользователю, что его пароль был изменен? Отправить письмо или сообщение в телеграм ?
	return types.StandardResponse[types.UserSelfDomain]{
		Message: "Пароль обновлен",
		Details: types.UserModelToSelfDomain(existingUser),
	}, nil
}

func (u *UserUsecase) UpdateUserRole(ctx context.Context, id uint, request types.UserUpdateRoleRequest) (types.StandardResponse[types.UserStaffDomain], *types.AppError) {
	existingUser, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.UserStaffDomain]{},
				types.ExtendAppError("Пользователь для новой роли не найден", fmt.Sprintf("Пользователь с id '%d' для обновления роли не найден", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.UserStaffDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	if existingUser.Role == types.UserRoleAdmin {
		return types.StandardResponse[types.UserStaffDomain]{},
			types.ExtendAppError("Нельзя менять роль у администратора", fmt.Sprintf("Попытка изменить роль администратора с id '%d'", id), err, types.ErrBadRequest)
	}
	if request.Role == int(types.UserRoleAdmin) {
		return types.StandardResponse[types.UserStaffDomain]{},
			types.ExtendAppError("Нельзя присвоить роль администратора", fmt.Sprintf("Попытка установить роль администратора пользователю с id '%d'", id), err, types.ErrBadRequest)
	}
	updates := map[string]interface{}{
		"role": request.Role,
	}
	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления роли", "Ошибка записи новой роли пользователя в бд")
		return types.StandardResponse[types.UserStaffDomain]{}, appError
	}
	return types.StandardResponse[types.UserStaffDomain]{
		Message: "Роль обновлена",
		Details: types.UserModelToStaffDomain(existingUser),
	}, nil
}

func (u *UserUsecase) GetUserById(ctx context.Context, id uint) (types.UserStaffDomain, *types.AppError) {
	user, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.UserStaffDomain{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь с id '%d' не найден", id), err, types.ErrNotFound)
		}
		return types.UserStaffDomain{},
			types.ExtendAppError("", "Ошибка поиска пользователя по id", err, types.ErrInternal)
	}
	return types.UserModelToStaffDomain(user), nil
}

func (u *UserUsecase) GetAuthUser(ctx context.Context, id uint) (types.UserSelfDomain, *types.AppError) {
	user, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.UserSelfDomain{},
				types.ExtendAppError("Действительный пользователь не найден", fmt.Sprintf("Действительный пользователь с id '%d' не найден", id), err, types.ErrNotFound)
		}
		return types.UserSelfDomain{},
			types.ExtendAppError("", "Ошибка поиска действительного пользователя по id", err, types.ErrInternal)
	}
	return types.UserModelToSelfDomain(user), nil
}

func (u *UserUsecase) GetUsers(ctx context.Context, filter types.UserFilter) (types.ListResponse[types.UserStaffDomain], *types.AppError) {
	if filter.Size < 1 {
		filter.Size = 10
	}
	users, err := u.repository.Gets(ctx, filter)
	if err != nil {
		return types.ListResponse[types.UserStaffDomain]{}, types.ExtendAppError("", "Ошибка получения пользователей", err, types.ErrInternal)
	}
	pages, err := u.repository.Pages(ctx, filter)
	if err != nil {
		return types.ListResponse[types.UserStaffDomain]{}, types.ExtendAppError("", "Ошибка получения страниц пользователей", err, types.ErrInternal)
	}
	return types.ListResponse[types.UserStaffDomain]{
		List: types.UserModelsToStaffDomains(users),
		Pagination: types.Pagination{
			CurrentPage: filter.Page,
			TotalPages:  pages,
			Size:        filter.Size,
		},
	}, nil
}

func (u *UserUsecase) checkTelegramAuth(request types.UserTGConnecting) bool {
	data := map[string]string{
		"auth_date": strconv.FormatInt(request.AuthDate, 10),
		"id":        strconv.FormatInt(request.Id, 10),
	}

	if request.FirstName != "" {
		data["first_name"] = request.FirstName
	}
	if request.LastName != "" {
		data["last_name"] = request.LastName
	}
	if request.Username != "" {
		data["username"] = request.Username
	}
	if request.PhotoUrl != "" {
		data["photo_url"] = request.PhotoUrl
	}

	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	var parts []string
	for _, k := range keys {
		parts = append(parts, fmt.Sprintf("%s=%s", k, data[k]))
	}

	dataCheckString := strings.Join(parts, "\n")

	// Логирование для отладки (временно оставь)
	slog.Info("telegram auth",
		"data_check_string", dataCheckString,
		"received_hash", request.Hash,
	)

	secret := sha256.Sum256([]byte(u.params.TGBotToken))
	mac := hmac.New(sha256.New, secret[:])
	mac.Write([]byte(dataCheckString))
	computedHash := hex.EncodeToString(mac.Sum(nil))
	return computedHash == request.Hash
}

func (u *UserUsecase) steamRequest(steamCustomId string) (uint64, *types.AppError) {
	steamParams := url.Values{}
	steamParams.Add("key", u.params.SteamApiToken)
	steamParams.Add("vanityurl", steamCustomId)
	response, err := http.Get(fmt.Sprintf("%s?%s", types.SteamResolveVanityURL, steamParams.Encode()))
	if err != nil {
		return 0,
			types.ExtendAppError("", "Ошибка выполнения запроса vanity url для получения steam id пользователя", err, types.ErrInternal)
	}
	defer response.Body.Close()
	var vanityResponse types.VanityUrlResponse
	if err = json.NewDecoder(response.Body).Decode(&vanityResponse); err != nil {
		return 0,
			types.ExtendAppError("", "Ошибка чтения ответа steam vanity url", err, types.ErrInternal)
	}
	if vanityResponse.Response.Success != 1 {
		return 0,
			types.ExtendAppError(fmt.Sprintf("Steam не смог найти ваш профиль, ответ Steam:'%s'", vanityResponse.Response.Message),
				fmt.Sprintf("Ошибка запроса steam id пользователя, ответ steam 'success %d, message: %s'", vanityResponse.Response.Success, vanityResponse.Response.Message), err, types.ErrInternal)
	}
	steamId, err := strconv.ParseUint(vanityResponse.Response.SteamId, 10, 64)
	if err != nil {
		return 0,
			types.ExtendAppError("", "Ошибка обработки steam id пользователя из ответа", err, types.ErrInternal)
	}
	return steamId, nil
}
