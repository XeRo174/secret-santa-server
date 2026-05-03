package usecase

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"io"
	"mime/multipart"
	"os"
	"path/filepath"
	"secret-santa/internal/pkg/dberrors"
	"secret-santa/internal/pkg/repository"
	"secret-santa/internal/pkg/types"
)

type MemberUsecase struct {
	repository      repository.MemberRepositoryI
	userRepository  repository.UserRepositoryI
	eventRepository repository.EventRepositoryI
	params          types.StaticParams
}

func NewMemberRepository(r repository.MemberRepositoryI, uRepo repository.UserRepositoryI, e repository.EventRepositoryI, params types.StaticParams) *MemberUsecase {
	return &MemberUsecase{
		repository:      r,
		userRepository:  uRepo,
		eventRepository: e,
		params:          params,
	}
}

func (u *MemberUsecase) NewMemberParticipation(ctx context.Context, userId uint) (types.StandardResponse[types.EventMemberDomain], *types.AppError) {
	activeEvent, err := u.eventRepository.GetActive(ctx, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Активное событие для принятия участия не найдено", "Активное событие для принятия участия не найдено", err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("", "Ошибка поиска активного события", err, types.ErrInternal)
	}

	user, err := u.userRepository.GetById(ctx, userId, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для принятия участия в событии не найден", userId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}

	if activeEvent.Status != types.EventStatusRegistration && activeEvent.Status != types.EventStatusStarted {
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("Регистрация на событие закрыта", "Попытка принять участие в событии с закрытой регистрацией", errors.New("event registration closed"), types.ErrBadRequest)
	}
	userRegionAllowed := struct {
		RegionGiverAllowed    bool
		RegionReceiverAllowed bool
	}{}
	//перебираем пары регионов события
	for _, regionPair := range activeEvent.RegionPairs {
		if regionPair.RegionGiverId == user.RegionId {
			userRegionAllowed.RegionGiverAllowed = true
		}
		if regionPair.RegionReceiverId == user.RegionId {
			userRegionAllowed.RegionReceiverAllowed = true
		}
	}
	//Если регион пользователя не доступен для дарения или для получения подарков
	if !userRegionAllowed.RegionReceiverAllowed || !userRegionAllowed.RegionGiverAllowed {
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("Вашего региона нет в списке для дарения или получения",
				"Региона пользователя нет в списке для дарения или получения",
				errors.New("user region not allowed"), types.ErrBadRequest)
	}
	//Считаем количество записавшихся не учитывая тех, кому отказали

	memberStatus := types.EventMemberStatusCandidate
	description := "Новый участник подал заявку"
	if activeEvent.Status == types.EventStatusRegistration {
		potentialCount := 0
		for _, member := range activeEvent.Members {
			if member.Status != types.EventMemberStatusDeclined {
				potentialCount++
			}
		}
		if user.SteamLink == "" || user.SteamId == nil || user.Wishes == "" || user.TGId == nil {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("В вашем профиле не указан steam или telegram или ваши пожелания пусты",
					"У пользователя не подключен steam, telegram или его пожелания пусты",
					errors.New("user has steam or tg or wishes empty"), types.ErrBadRequest)
		}
		//Если количество участников равно или превышает объект, то записываем участника в резерв
		if potentialCount >= activeEvent.Capacity {
			memberStatus = types.EventMemberStatusReserve
		}
	} else {
		var lastUserMember types.EventMemberModel
		for _, eventMember := range activeEvent.Members {
			if eventMember.UserId == userId {
				lastUserMember = eventMember
			}
		}
		if lastUserMember.Status != types.EventMemberStatusHandled {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Нельзя повторно подать заявку, если не обработна предыдущая",
					"Пользователь пытается подать заявку на повторное участвие не обработав прошлое участие",
					errors.New("user try repeated participation while his member status not handled"), types.ErrBadRequest)
		}
		description = "Повторная заявка зафиксирована"
		memberStatus = types.EventMemberStatusRepeated
	}

	newMember := types.EventMemberModel{
		UserId:      userId,
		EventId:     activeEvent.ID,
		Status:      memberStatus,
		Description: description, //todo Заметка. Как формировать описание к заявке ? Изначально это поле на случай отказа в участии, чтобы Админ объяснил почему ты не можешь участвовать
	}
	newMember, err = u.repository.Create(ctx, newMember)
	if err != nil {
		appError := dberrors.Map(err, "Ошибка подачи заявки на участие", "Ошибка записи пользователя как участника в событии")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Заявка уже была подана"
		}
		return types.StandardResponse[types.EventMemberDomain]{}, appError
	}
	return types.StandardResponse[types.EventMemberDomain]{
		Message: "Заявка принята",
		Details: types.EventMemberToDomain(newMember),
	}, nil
}

func (u *MemberUsecase) GetUserInActiveEvent(ctx context.Context, userId uint) (types.UserSantaDomain, *types.AppError) {
	activeEvent, err := u.eventRepository.GetActive(ctx, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.UserSantaDomain{},
				types.ExtendAppError("Активное событие для принятия участия не найдено", "Активное событие для принятия участия не найдено", err, types.ErrNotFound)
		}
		return types.UserSantaDomain{},
			types.ExtendAppError("", "Ошибка поиска активного события", err, types.ErrInternal)
	}
	var participations []types.ParticipationDomain
	var user types.UserModel
	for _, member := range activeEvent.Members {
		if member.UserId != userId {
			continue
		}
		user = member.User
		var pair types.EventMemberPairModel
		var grand types.UserGrandDomain
		var santaPair types.SantaPairDomain
		var grandPair types.GrandPairDomain
		if len(member.GiverPairs) > 0 {
			pair = member.GiverPairs[len(member.GiverPairs)-1]
			santaPair = types.SantaToDomain(pair)
			if activeEvent.Status == types.EventStatusStarted || activeEvent.Status == types.EventStatusStopped {
				grand = types.UserModelToGrandDomain(pair.MemberReceiver.User, pair)
			}
		}
		if len(member.ReceiverPairs) > 0 {
			pair = member.ReceiverPairs[len(member.ReceiverPairs)-1]
			grandPair = types.GrandToDomain(pair)
		}
		participations = append(participations, types.ParticipationDomain{
			Member:    types.EventMemberToShortDomain(member),
			Grand:     grand,
			SantaPair: santaPair,
			GrandPair: grandPair,
		})
	}
	if len(participations) == 0 {
		return types.UserSantaDomain{},
			types.ExtendAppError("", "Пользователь не является участником события", errors.New("user is not a event member"), types.ErrNotFound)
	}

	return types.UserSantaDomain{
		User:           types.UserModelToDomain(user),
		EventId:        activeEvent.ID,
		Participations: participations,
	}, nil
}

func (u *MemberUsecase) MemberAllow(ctx context.Context, memberId uint, request types.EventMemberAllowRequest) (types.StandardResponse[types.EventMemberDomain], *types.AppError) {
	activeEvent, err := u.eventRepository.GetActive(ctx, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Активное событие для работы с участниками не найдено", "Активное событие для обработки участников не найдено", err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("", "Ошибка поиска активного события", err, types.ErrInternal)
	}
	member, err := u.repository.GetById(ctx, memberId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Участник не найден", fmt.Sprintf("Участник с id '%d' для обработки участия не найден", memberId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования участника", err, types.ErrInternal)
	}
	//todo Вопрос. Если у события открыта регистрация или идет обработка, то мы можем ставить статусы только Confirmed или Declined.
	// Если мы события запущено, то мы можем ставить ставить статусы Гринч(?) надо добавить еще один статус "Готовый" или будем смотреть на статус пары участников где он даритель?

	if activeEvent.Status == types.EventStatusCreated || activeEvent.Status == types.EventStatusStopped {
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("Событие только создано или завершено, изменение статусов участников недоступно", "Ошибка установки статуса участника созданного или завершенного события", errors.New("event status mismatch"), types.ErrBadRequest)
	}

	status := types.EventMemberStatusDeclined
	if request.Allow {
		status = types.EventMemberStatusConfirmed
	}

	updates := map[string]interface{}{
		"status":      status,
		"description": request.DeclineReason,
	}
	if err = u.repository.Update(ctx, memberId, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка изменения статуса участника", "Ошибка записи нового статуса участника события в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Этот участник в этом событии уже имеет данный статус в другой записи"
		}
		return types.StandardResponse[types.EventMemberDomain]{}, appError
	}
	member.Status = status
	member.Description = request.DeclineReason

	return types.StandardResponse[types.EventMemberDomain]{
		Message: "Установлен новый статус участника " + member.User.Name,
		Details: types.EventMemberToDomain(member),
	}, nil
}

func (u *MemberUsecase) MemberHandled(ctx context.Context, memberId uint) (types.StandardResponse[types.EventMemberDomain], *types.AppError) {
	member, err := u.repository.GetById(ctx, memberId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventMemberDomain]{},
				types.ExtendAppError("Участник не найден", fmt.Sprintf("Участник с id '%d' для обработки  не найден", memberId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования участника", err, types.ErrInternal)
	}
	giverConfirm := false
	receiverConfirm := false
	for _, giverPair := range member.GiverPairs {
		if giverPair.Status == types.EventMemberPairStatusConfirmed {
			giverConfirm = true
			break
		}
	}
	for _, receiverPair := range member.ReceiverPairs {
		if receiverPair.Status == types.EventMemberPairStatusConfirmed {
			receiverConfirm = true
			break
		}
	}
	if giverConfirm && receiverConfirm {
		updates := map[string]interface{}{
			"status": types.EventMemberStatusHandled,
		}
		if err = u.repository.Update(ctx, memberId, updates); err != nil {
			appError := dberrors.Map(err, "Ошибка изменения статуса участника", "Ошибка записи нового статуса участника события в бд")
			return types.StandardResponse[types.EventMemberDomain]{}, appError
		}
	} else {
		return types.StandardResponse[types.EventMemberDomain]{},
			types.ExtendAppError("Нельзя установить статус обработан, если он не подтвердил получение подарков и его внук не подтвердил получение подарков от него",
				"Попытка изменить статус участника на обработанного, пока он не подтвердил, что получил подарки и пока его внук не подтвердил, что получил от него подарки",
				errors.New("attempt to set member status as handled while his grand and santa member pair not confirmed"), types.ErrBadRequest)
	}
	member.Status = types.EventMemberStatusHandled
	return types.StandardResponse[types.EventMemberDomain]{
		Message: "Участник обработан",
		Details: types.EventMemberToDomain(member),
	}, nil
}

func (u *MemberUsecase) CreateReport(ctx context.Context, userId uint, request types.GiftReportRequest, giftImage *multipart.FileHeader) (types.StandardResponse[types.GiftReportDomain], *types.AppError) {
	userAsMembers, err := u.repository.GetsByUserId(ctx, userId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.GiftReportDomain]{},
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для принятия участия в событии не найден", userId), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.GiftReportDomain]{}, types.ExtendAppError("", "Ошибка поиска участников события по user id ", err, types.ErrInternal)
	}
	var activePair types.EventMemberPairModel
	var targetMember types.EventMemberModel
	for _, member := range userAsMembers {
		//Пропускаем те записи участника, где событие не запущено
		if member.Event.Status != types.EventStatusStarted {
			continue
		}
		//
		for _, giverPair := range member.GiverPairs {
			if giverPair.Status != types.EventMemberPairStatusConfirmed && giverPair.Status != types.EventMemberPairStatusCompensate {
				targetMember = member
				activePair = giverPair
			}
		}
	}
	var giftType types.MemberPairGiftReportType
	switch request.GiftType {
	case 0:
		giftType = types.MemberPairGiftReportTypeSteamGift
	case 1:
		giftType = types.MemberPairGiftReportTypeKey
	case 2:
		giftType = types.MemberPairGiftReportTypeAnotherPlatform
	default:
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Тип подарка в отчете не распознан", fmt.Sprintf("Тип подарка не определен, значение поля %d", request.GiftType), errors.New("gift type in report not allowed"), types.ErrBadRequest)
	}

	giftImageFile, err := giftImage.Open()
	if err != nil {
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Не удалось обработать файл отчета дарения", "Ошибка открытия файла для чтения", err, types.ErrInternal)
	}
	hash := sha256.New()
	if _, err = io.Copy(hash, giftImageFile); err != nil {
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Не удалось обработать файл отчета дарения", "Не удалось прочитать файл для получения хэша", err, types.ErrInternal)
	}

	hashInBytes := hash.Sum(nil)
	hashString := hex.EncodeToString(hashInBytes)

	extension := filepath.Ext(giftImage.Filename)
	newFileName := hashString + extension

	giftImagePath := filepath.Join(u.params.GiftReportImagesPath, newFileName)
	createdFile, err := os.Create(giftImagePath)
	if err != nil {
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Не удалось обработать файл отчета дарения", fmt.Sprintf("Не удалось создать файл '%s' для записи изображения отчета дарения", giftImagePath), err, types.ErrInternal)
	}
	defer createdFile.Close()
	if _, err = giftImageFile.Seek(0, 0); err != nil {
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Не удалось обработать файл отчета дарения", fmt.Sprintf("Не удалось сбросить точку чтения файла '%s' для записи изображения отчета дарения", giftImagePath), err, types.ErrInternal)
	}
	if _, err = io.Copy(createdFile, giftImageFile); err != nil {
		return types.StandardResponse[types.GiftReportDomain]{},
			types.ExtendAppError("Не удалось обработать файл отчета дарения", "Не удалось записать данные файла отчета дарения в созданный файл", err, types.ErrInternal)
	}
	report := types.GiftReportModel{
		MemberPairId:  activePair.ID,
		GameName:      request.GameName,
		GiftType:      giftType,
		GiftImagePath: newFileName,
		Status:        types.MemberPairGiftReportStatusSend,
	}

	if activePair.Status == types.EventMemberPairStatusAwait {
		updates := map[string]interface{}{
			"status": types.EventMemberPairStatusReported,
		}
		report, err = u.repository.CreateReportTransaction(ctx, report, activePair.ID, updates)
		if err != nil {
			appError := dberrors.Map(err, "Не подтвердить получение ", "Ошибка записи первого отчета и обновления статуса пары участников в транзакции")
			return types.StandardResponse[types.GiftReportDomain]{}, appError
		}
	} else {
		report, err = u.repository.CreateReport(ctx, report)
		if err != nil {
			return types.StandardResponse[types.GiftReportDomain]{},
				dberrors.Map(err, "Не удалось записать отчет дарения", "Ошибка записи данных отчета дарения в бд")
		}
	}
	activePair.Reports = append(activePair.Reports, report)
	targetMember.GiverPairs = append(targetMember.GiverPairs, activePair)

	return types.StandardResponse[types.GiftReportDomain]{
		Message: "Отчет записан",
		Details: types.GiftReportToDomain(report),
	}, nil
}

func (u *MemberUsecase) GetReportImage(ctx context.Context, userId, reportId uint) (string, *types.AppError) {
	user, err := u.userRepository.GetById(ctx, userId, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "",
				types.ExtendAppError("Пользователь не найден", fmt.Sprintf("Пользователь '%d' для принятия участия в событии не найден", userId), err, types.ErrNotFound)
		}
		return "",
			types.ExtendAppError("", "Ошибка проверки существования пользователя", err, types.ErrInternal)
	}
	report, err := u.repository.GetReportById(ctx, reportId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return "",
				types.ExtendAppError("Отчет дарения не найден", "Отчет дарения для отображения изображения не найден", err, types.ErrNotFound)
		}
		return "",
			types.ExtendAppError("", "Ошибка проверки получения отчета дарения по id", err, types.ErrInternal)
	}
	if report.MemberPair.MemberGiver.User.ID != user.ID && user.Role != types.UserRoleAdmin {
		return "",
			types.ExtendAppError("",
				fmt.Sprintf("Нет доступа для просмотра изображения отчета %d", reportId), errors.New("not access for gift report image"), types.ErrForbidden)
	}
	return filepath.Join(u.params.GiftReportImagesPath, report.GiftImagePath), nil
}

func (u *MemberUsecase) ConfirmReceived(ctx context.Context, userId, pairId uint) (types.StandardResponse[string], *types.AppError) {
	pair, err := u.eventRepository.GetMemberPairById(ctx, pairId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[string]{},
				types.ExtendAppError("Пара участников не найдена", fmt.Sprintf("Пара участников с id '%d' для подтверждения дарения не найдена", pairId), err, types.ErrNotFound)
		}
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка проверки существования пары участников события", err, types.ErrInternal)
	}
	if pair.MemberReceiver.UserId != userId {
		return types.StandardResponse[string]{},
			types.ExtendAppError("У вас нет доступа для подтверждения получения", "Иной пользователь пытался подтвердить получение подарков", errors.New("attempt to confirm gift received by other user"), types.ErrForbidden)
	}

	if pair.Status != types.EventMemberPairStatusReported {
		return types.StandardResponse[string]{},
			types.ExtendAppError("Невозможно подтвердить", "Статус пары участников не позволят подтвердить получение", errors.New("member pair status is not allowed to confirm gift received"), types.ErrBadRequest)
	}
	updates := map[string]interface{}{
		"status": types.EventMemberPairStatusConfirmed,
	}
	if err = u.eventRepository.UpdateMemberPair(ctx, pairId, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка подтверждения дарения", "Ошибка записи нового статуса пары участников 'Подтверждения дарения' в бд")
		return types.StandardResponse[string]{}, appError
	}
	return types.StandardResponse[string]{
		Message: "Дарение подтверждено",
		Details: "",
	}, nil
}

//todo прописать механизм отчетности (указать что подарил имя+скрин, возможно несколько)
// прописать возможное повторное участие. Возможно вещаем уникальность на участника события(Код события, Код пользователя, Статус пользователя).
// Если статус пары участников где он даритель, стал равен статусу Дарение подтверждение, позволяем участнику подать заявку на повторное участие(отдельный endpoint).
// В таком случае мы опять добавляем его в список, но уже повторных(Либо делать 2 списка просто ожидающих первичной регистрации и повторного дарения, либо делать статус Повторное дарение).
// Администратор будет просматривать, что например у нас набралось 20 участников со статусом Повторное дарение или в списке Повторного дарения и повторно запусти генерацию пар участников только из этих участников с теми же парами регионов события. Этот endpoint в event usecase надо
