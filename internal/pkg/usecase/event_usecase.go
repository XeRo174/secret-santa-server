package usecase

import (
	"context"
	"errors"
	"fmt"
	"gorm.io/gorm"
	"log/slog"
	"math/rand"
	"secret-santa/internal/pkg/dberrors"
	"secret-santa/internal/pkg/repository"
	"secret-santa/internal/pkg/types"
	"sort"
	"strings"
	"time"
)

type EventUsecase struct {
	repository repository.EventRepositoryI
}

func NewEventUsecase(repository repository.EventRepositoryI) *EventUsecase {
	return &EventUsecase{
		repository: repository,
	}
}

func (u *EventUsecase) CreateEvent(ctx context.Context, request types.EventRequest) (types.StandardResponse[types.EventShortDomain], *types.AppError) {
	newEvent, err := u.repository.Create(ctx, types.EventModel{Name: request.Name, Description: request.Description, Status: types.EventStatusCreated, Capacity: request.Capacity})
	if err != nil {
		appError := dberrors.Map(err, "Ошибка создания события", "Ошибка записи события в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Имя события уже занято"
		}
		return types.StandardResponse[types.EventShortDomain]{}, appError
	}
	return types.StandardResponse[types.EventShortDomain]{
		Message: "Событие создано",
		Details: types.EventModelToShortDomain(newEvent),
	}, nil
}

func (u *EventUsecase) UpdateEvent(ctx context.Context, id uint, request types.EventRequest) (types.StandardResponse[types.EventDomain], *types.AppError) {
	existingEvent, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventDomain]{},
				types.ExtendAppError("Обновляемое событие не найдено", fmt.Sprintf("Событие с id '%d' для обновления не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	updates := map[string]interface{}{
		"name":        request.Name,
		"description": request.Description,
		"capacity":    request.Capacity,
	}
	//todo Вопрос. Что если новый лимит участников меньше, чем количество участников подавших заявку? Варианты:
	// 1. отклонять обновление вообще.
	// 2. пропускать это поле, имя и описание будет обновлено.
	// 3. устанавливать лимит на количество участников, при этом также надо будет учитывать статусы участников.

	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка обновления события", "Ошибка записи новых данных события в бд")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Имя события уже занято"
		}
		return types.StandardResponse[types.EventDomain]{}, appError
	}
	existingEvent.Name = request.Name
	existingEvent.Description = request.Description
	existingEvent.Capacity = request.Capacity
	return types.StandardResponse[types.EventDomain]{
		Message: "Событие обновлено",
		Details: types.EventModelToDomain(existingEvent),
	}, nil
}

func (u *EventUsecase) UpdateEventStatus(ctx context.Context, id uint, eventStatus types.EventStatus) (types.StandardResponse[types.EventDomain], *types.AppError) {
	existingEvent, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventDomain]{},
				types.ExtendAppError("Событие для смены статуса не найдено", fmt.Sprintf("Событие с id '%d' для смены статуса не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	// todo Вопрос. Какие дополнительные проверки перед сменой статуса события
	var errorMessage string
	var checkActive bool
	switch eventStatus {
	case types.EventStatusRegistration:
		//Подан запрос на открытие регистрации. Открывать регистрацию можно только у новых событий
		//todo Заметка. дополнительные проверки, что у нас настроены пары регионов, банально: Количество участников больше 0; Количество пар регионов больше 0; Каждый указанный регион может дарить и получать подарки
		checkActive = true
		if existingEvent.Status != types.EventStatusCreated {
			errorMessage = "Нельзя запускать регистрацию для не новых событий"
		}
		if len(existingEvent.RegionPairs) == 0 {
			errorMessage = "Нельзя запускать регистрацию если не настроены пары регионов для принятия участия"
		}
		uniqueRegions := make(map[uint]types.RegionModel)
		for _, regionPair := range existingEvent.RegionPairs {
			uniqueRegions[regionPair.RegionGiverId] = regionPair.RegionGiver
			uniqueRegions[regionPair.RegionReceiverId] = regionPair.RegionReceiver
		}

		var messages []string
		for _, uniqueRegion := range uniqueRegions {
			regionAsReceiver := false
			regionAsGiver := false
			for _, regionPair := range existingEvent.RegionPairs {
				if uniqueRegion.ID == regionPair.RegionGiverId {
					regionAsGiver = true
				}
				if uniqueRegion.ID == regionPair.RegionReceiverId {
					regionAsReceiver = true
				}
			}
			if !regionAsReceiver {
				messages = append(messages, fmt.Sprintf("Регион %s не указан как получатель", uniqueRegion.Name))
			}
			if !regionAsGiver {
				messages = append(messages, fmt.Sprintf("Регион %s не указан как даритель", uniqueRegion.Name))
			}
		}
		if len(messages) > 0 {
			errorMessage = strings.Join(messages, "Нельзя запустить регистрацию. ")
		}
	case types.EventStatusProcessing:
		//Подан запрос на закрытие регистрации. Закрывать регистрацию можно только, если она была открыта
		//todo Заметка. дополнительные проверки, что у нас набралось хоть какой-то минимальный набор участников
		checkActive = true
		if existingEvent.Status != types.EventStatusRegistration {
			errorMessage = "Нельзя закрыть регистрацию на обработку заявок, если регистрация на событие не была открыта"
		}
		if len(existingEvent.Members) == 0 {
			errorMessage = "Нельзя закрывать регистрацию, участников нет"
		}
		//todo минимальный набор надо какой-то
	case types.EventStatusStarted:
		//Подан запрос на запуск события. Запускать событие можно только если была запущена обработка заявок
		//todo Заметка. дополнительные проверки, что у каждого участника есть внук и Санта
		checkActive = true
		var confirmedMembers, confirmedPair []types.EventMemberModel
		for _, member := range existingEvent.Members {
			if member.Status == types.EventMemberStatusConfirmed {
				confirmedMembers = append(confirmedMembers, member)
			}
		}
		for _, regionPair := range existingEvent.RegionPairs {
			for _, memberPair := range regionPair.MemberPairs {
				if memberPair.MemberGiverId != 0 && memberPair.MemberReceiverId != 0 {
					confirmedPair = append(confirmedPair, memberPair.MemberGiver)
				}
			}
		}
		if len(confirmedPair) != len(confirmedMembers) {
			errorMessage = "Не у всех участников есть внуки/Санты, нельзя запускать событие"
		}
		if existingEvent.Status != types.EventStatusProcessing {
			errorMessage = "Нельзя запускать событие, если не были обработаны заявки"
		}
	default:
	}
	if errorMessage != "" {
		return types.StandardResponse[types.EventDomain]{},
			types.ExtendAppError(errorMessage, errorMessage, errors.New("the current event status is not acceptable"), types.ErrBadRequest)
	}
	if checkActive {
		activeEvent, err := u.repository.GetActive(ctx, "")
		if err != nil {
			if !errors.Is(err, gorm.ErrRecordNotFound) {
				return types.StandardResponse[types.EventDomain]{},
					types.ExtendAppError("Ошибка проверки активного события", "Ошибка получения активного события для проверки перед изменение статуса события", err, types.ErrInternal)
			}
		}
		if activeEvent.ID != existingEvent.ID && activeEvent.ID != 0 {
			return types.StandardResponse[types.EventDomain]{},
				types.ExtendAppError(fmt.Sprintf("Уже есть активное событие %s, его статус %s", activeEvent.Name, activeEvent.Status.String()),
					"Ошибка получения активного события для проверки перед изменение статуса события", err, types.ErrInternal)
		}
	}
	updates := map[string]interface{}{
		"status": eventStatus,
	}
	if err = u.repository.Update(ctx, id, updates); err != nil {
		appError := dberrors.Map(err, "Ошибка запуска следующей стадии события", "Ошибка записи нового статуса события в бд")
		//todo Заметка. Если мы можем иметь только одно активное событие, то на поле статуса модели События надо вещать индекс, отвечающий за уникальность,
		// так мы недопустим несколько запущенных событий. Соответственно сюда надо проверку CONFLICT
		return types.StandardResponse[types.EventDomain]{}, appError
	}
	existingEvent.Status = eventStatus
	return types.StandardResponse[types.EventDomain]{
		Message: "Новый статус установлен",
		Details: types.EventModelToDomain(existingEvent),
	}, nil
}

func (u *EventUsecase) GetEventById(ctx context.Context, id uint) (types.EventDomain, *types.AppError) {
	event, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.EventDomain{},
				types.ExtendAppError("Событие не найдено", fmt.Sprintf("Событие с id '%d' не найдено", id), err, types.ErrNotFound)
		}
		return types.EventDomain{},
			types.ExtendAppError("", "Ошибка поиска события по id", err, types.ErrInternal)
	}
	return types.EventModelToDomain(event), nil
}

func (u *EventUsecase) GetActiveEvent(ctx context.Context) (types.EventPublicDomain, *types.AppError) {
	event, err := u.repository.GetActive(ctx, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.EventPublicDomain{},
				types.ExtendAppError("Активное событие не найдено", "Активное событие не найдено", err, types.ErrNotFound)
		}
		return types.EventPublicDomain{},
			types.ExtendAppError("", "Ошибка поиска активного события", err, types.ErrInternal)
	}
	return types.EventModelToPublicDomain(event), nil
}

func (u *EventUsecase) GetEvents(ctx context.Context, filter types.EventFilter) (types.ListResponse[types.EventShortDomain], *types.AppError) {
	if filter.Size < 1 {
		filter.Size = 10
	}
	events, err := u.repository.Gets(ctx, filter)
	if err != nil {
		return types.ListResponse[types.EventShortDomain]{}, types.ExtendAppError("", "Ошибка получения событий", err, types.ErrInternal)
	}
	pages, err := u.repository.Pages(ctx, filter)
	if err != nil {
		return types.ListResponse[types.EventShortDomain]{}, types.ExtendAppError("", "Ошибка получения страниц событий", err, types.ErrInternal)
	}
	return types.ListResponse[types.EventShortDomain]{
		List: types.EventModelsToShortDomains(events),
		Pagination: types.Pagination{
			CurrentPage: filter.Page,
			TotalPages:  pages,
			Size:        filter.Size,
		},
	}, nil
}

func (u *EventUsecase) DeleteEvent(ctx context.Context, id uint) (types.StandardResponse[string], *types.AppError) {
	_, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[string]{},
				types.ExtendAppError("Удаляемое событие не найдено", fmt.Sprintf("Событие с id '%d' для удаления не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	// todo Вопрос. Нужно ли вообще удаление события и какие проверки добавить, чтобы не удалить событие случайно ? Например добавить новый статус события "Заброшенное", только события с этим статусом могут быть удалена
	if err = u.repository.Delete(ctx, id); err != nil {
		return types.StandardResponse[string]{},
			dberrors.Map(err, "Ошибка удаления события", "Ошибка удаления события из бд")
	}
	return types.StandardResponse[string]{
		Message: "Событие удалено",
		Details: "",
	}, nil
}

// -- Обработка пар регионов

func (u *EventUsecase) CreateEventRegionPair(ctx context.Context, id uint, request types.EventRegionPairRequest) (types.StandardResponse[types.EventRegionPairPublicDomain], *types.AppError) {
	event, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventRegionPairPublicDomain]{},
				types.ExtendAppError("Событие не найдено", fmt.Sprintf("Событие с id '%d' для создания пары регионов не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	if event.Status != types.EventStatusCreated {
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("Нельзя создавать пары регионов события не нового события", "Пары регионов можно создавать только для нового события", err, types.ErrBadRequest)
	}
	//todo Заметка. Если в запросе переданные ошибочные данные регионов, например ошибка в select или option с указанием несуществующего id региона, то нужно ли проверять каждый из регионов на существование на стороне сервера перед созданием
	newRegionPair := types.EventRegionPairModel{
		EventId:          id,
		RegionGiverId:    uint(request.RegionGiverId),
		RegionReceiverId: uint(request.RegionReceiverId),
		Budget:           request.Budget,
	}
	newRegionPair, err = u.repository.CreateRegionPair(ctx, newRegionPair)
	if err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи пары регионов")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Данные пары регионов дублируются"
		}
		return types.StandardResponse[types.EventRegionPairPublicDomain]{}, appError
	}
	return types.StandardResponse[types.EventRegionPairPublicDomain]{
		Message: "Пара регионов создана",
		Details: types.EventRegionPairToPublicDomain(newRegionPair),
	}, nil
}

func (u *EventUsecase) UpdateEventRegionPair(ctx context.Context, id, pairId uint, request types.EventRegionPairRequest) (types.StandardResponse[types.EventRegionPairPublicDomain], *types.AppError) {
	event, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventRegionPairPublicDomain]{},
				types.ExtendAppError("Событие не найдено", fmt.Sprintf("Событие с id '%d' для обновления пары регионов не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	if event.Status != types.EventStatusCreated {
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("Нельзя обновлять пары регионов не нового события", "Пары регионов можно обновлять только у нового события", err, types.ErrBadRequest)
	}
	regionPair, err := u.repository.GetRegionPairById(ctx, pairId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventRegionPairPublicDomain]{},
				types.ExtendAppError("Пара регионов не найдена", fmt.Sprintf("Пара регионов с id '%d' события '%d' для обновления не найдена", pairId, id), err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("", "Ошибка проверки существования пары регионов события", err, types.ErrInternal)
	}
	//todo Вопрос. Это вероятно лишняя проверка, ведь выше мы проверяем статус события, но опишу действие все равно.
	// Если у нас уже есть участники этой пары регионов, значит регистрация на событие уже закрыта и участники сформированы в пары. Изменить пару регионов значит затронуть то, на что подписались участники.
	// Если данные полей RegionReceiverId или RegionGiverId из базы данных отличаются от данных в request, значит изменен регион даритель или получатель, менять регионы после создания запрещается.
	// Лучше удалить текущую пару и создать новую, правильную.
	// Обновление пары регионов затрагивает только бюджет, например надо подкорректировать бюджет из-за изменения курса валют.
	// ....
	// Если я сам ограничиваю данные для обновления, зачем я тут делаю проверку несоответствия регионов в базе и в запросе, надо просто оставить проверку длины участников....
	if len(regionPair.MemberPairs) > 0 && regionPair.RegionReceiverId != uint(request.RegionReceiverId) && regionPair.RegionGiverId != uint(request.RegionGiverId) {
		return types.StandardResponse[types.EventRegionPairPublicDomain]{},
			types.ExtendAppError("Нельзя обновлять пары регионов если у них уже прописаны участники",
				"Пары регионов можно обновлять только если у них еще нет участников или это касается только бюджета",
				errors.New("region pair update not acceptable"),
				types.ErrBadRequest)
	}

	updates := map[string]interface{}{
		//"region_giver_id":    request.RegionGiverId,
		//"region_receiver_id": request.RegionReceiverId,
		"budget": request.Budget,
	}
	if err = u.repository.UpdateRegionPair(ctx, pairId, updates); err != nil {
		appError := dberrors.Map(err, "", "Ошибка записи пары регионов")
		if appError.AppErrorCode == "CONFLICT" {
			appError.Message = "Данные пары регионов дублируются"
		}
		return types.StandardResponse[types.EventRegionPairPublicDomain]{}, appError
	}
	regionPair.Budget = request.Budget
	return types.StandardResponse[types.EventRegionPairPublicDomain]{
		Message: "Пара регионов обновлена",
		Details: types.EventRegionPairToPublicDomain(regionPair),
	}, nil
}

func (u *EventUsecase) DeleteEventRegionPair(ctx context.Context, id, pairId uint) (types.StandardResponse[string], *types.AppError) {
	event, err := u.repository.GetById(ctx, id, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[string]{},
				types.ExtendAppError("Событие не найдено", fmt.Sprintf("Событие с id '%d' для удаления пары регионов не найдено", id), err, types.ErrNotFound)
		}
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка проверки существования события", err, types.ErrInternal)
	}
	if event.Status != types.EventStatusCreated {
		return types.StandardResponse[string]{},
			types.ExtendAppError("Нельзя удалять пары регионов не нового события", "Пары регионов можно удалять только у нового события", err, types.ErrBadRequest)
	}
	regionPair, err := u.repository.GetRegionPairById(ctx, pairId)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[string]{},
				types.ExtendAppError("Пара регионов не найдена", fmt.Sprintf("Пара регионов с id '%d' события '%d' для удаления не найдена", pairId, id), err, types.ErrNotFound)
		}
		return types.StandardResponse[string]{},
			types.ExtendAppError("", "Ошибка проверки существования пары регионов события", err, types.ErrInternal)
	}
	// todo Вопрос. Здесь также проверка участников лишняя, ведь нельзя записаться на участие в Созданном событии, должен быть статус Открытой регистрации
	if len(regionPair.MemberPairs) > 0 {
		return types.StandardResponse[string]{},
			types.ExtendAppError("Нельзя удалить пару регионов если у них уже прописаны участники",
				"Пары регионов можно удалять только если у них еще нет участников",
				errors.New("region pair delete not acceptable"),
				types.ErrBadRequest)
	}
	if err = u.repository.DeleteRegionPair(ctx, pairId); err != nil {
		return types.StandardResponse[string]{},
			dberrors.Map(err, "", "Ошибка удаления пары регионов")
	}
	return types.StandardResponse[string]{
		Message: "Пара регионов события удалена",
		Details: "",
	}, nil
}

type SantaBipartiteMatchV2 struct {
	graph      [][]int
	santaSize  int
	grandSize  int
	matchGrand []int
	vis        []bool
}

func (sbm *SantaBipartiteMatchV2) dfs(santaIndex int) bool {
	for _, grandIndex := range sbm.graph[santaIndex] {
		if !sbm.vis[grandIndex] {
			sbm.vis[grandIndex] = true
			if sbm.matchGrand[grandIndex] < 0 || sbm.dfs(sbm.matchGrand[grandIndex]) {
				sbm.matchGrand[grandIndex] = santaIndex
				return true
			}
		}
	}
	return false
}

func (sbm *SantaBipartiteMatchV2) MaxMatching() int {
	sbm.matchGrand = make([]int, sbm.grandSize)
	for grandIndex := range sbm.matchGrand {
		sbm.matchGrand[grandIndex] = -1
	}

	result := 0 //Количество пар
	for santaIdx := 0; santaIdx < sbm.santaSize; santaIdx++ {
		sbm.vis = make([]bool, sbm.grandSize)
		if sbm.dfs(santaIdx) {
			result++
		}
	}
	return result
}

func (u *EventUsecase) Shuffle(ctx context.Context) (types.StandardResponse[types.EventDomain], *types.AppError) {
	activeEvent, err := u.repository.GetActive(ctx, "")
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return types.StandardResponse[types.EventDomain]{},
				types.ExtendAppError("Активное событие не найдено", "Активное событие для тасовки не найдено", err, types.ErrNotFound)
		}
		return types.StandardResponse[types.EventDomain]{},
			types.ExtendAppError("", "Ошибка поиска события активного события", err, types.ErrInternal)
	}

	type DependenceRegion struct {
		Region  types.RegionModel
		Members []types.EventMemberModel
	}

	type RegionDetails struct {
		RegionInfo types.RegionModel
		Members    []types.EventMemberModel
		Dependence []DependenceRegion
	}

	giverArray := make([]RegionDetails, 0)

	for _, regionPair := range activeEvent.RegionPairs {
		giverDetails := RegionDetails{}
		receiverDependencies := DependenceRegion{}
		for _, eventMember := range activeEvent.Members {
			if eventMember.Status != types.EventMemberStatusConfirmed {
				continue
			}
			if eventMember.User.Region.ID == regionPair.RegionReceiverId {
				receiverDependencies.Region = regionPair.RegionReceiver
				receiverDependencies.Members = append(receiverDependencies.Members, eventMember)
			}
			if eventMember.User.Region.ID == regionPair.RegionGiverId {
				memberRepeat := false
				for _, regionMember := range giverDetails.Members {
					if regionMember.ID == eventMember.ID {
						memberRepeat = true
					}
				}
				if !memberRepeat {
					giverDetails.Members = append(giverDetails.Members, eventMember)
				}
			}
		}
		giverDetails.RegionInfo = regionPair.RegionGiver
		giverDetails.Dependence = append(giverDetails.Dependence, receiverDependencies)

		regionDuplicateIndex := -1
		for i, giverElement := range giverArray {
			if giverElement.RegionInfo.ID == regionPair.RegionGiverId {
				regionDuplicateIndex = i
			}
		}
		if regionDuplicateIndex != -1 {
			giverArray[regionDuplicateIndex].Dependence = append(giverArray[regionDuplicateIndex].Dependence, receiverDependencies)
		} else {
			giverArray = append(giverArray, giverDetails)
		}
	}

	type SantaPossibilities struct {
		Santa     types.EventMemberModel
		Grandsons []types.EventMemberModel
	}

	var result []SantaPossibilities
	for _, value := range giverArray {
		for _, member := range value.Members {
			a := SantaPossibilities{}
			a.Santa = member
			for _, dep := range value.Dependence {
				for _, grand := range dep.Members {
					if grand.ID != member.ID {
						a.Grandsons = append(a.Grandsons, grand)
					}
				}
			}
			result = append(result, a)
		}
	}
	sort.Slice(result, func(i, j int) bool {
		return len(result[i].Grandsons) < len(result[j].Grandsons)
	})

	santaIdToIndex := map[uint]int{}
	var santaIndexToId []uint

	grandIdToIndex := map[uint]int{}
	var grandIndexToId []uint

	for i, v := range result {
		santaIdToIndex[v.Santa.ID] = i
		santaIndexToId = append(santaIndexToId, v.Santa.ID)

		for _, grand := range v.Grandsons {
			_, exist := grandIdToIndex[grand.ID]
			if !exist {
				grandIndexToId = append(grandIndexToId, grand.ID)
				grandIdToIndex[grand.ID] = len(grandIndexToId) - 1
			}
		}
	}

	bmv2 := SantaBipartiteMatchV2{
		graph:     make([][]int, len(result)),
		santaSize: len(result),
		grandSize: len(grandIndexToId),
	}

	for santaIndex := range result {
		var grandsIndexes []int
		for _, grand := range result[santaIndex].Grandsons {
			grandsIndexes = append(grandsIndexes, grandIdToIndex[grand.ID])
		}
		bmv2.graph[santaIndex] = grandsIndexes
	}
	r := rand.New(rand.NewSource(time.Now().UnixNano()))
	for santaIndex := range bmv2.graph {
		r.Shuffle(len(bmv2.graph[santaIndex]), func(i, j int) {
			bmv2.graph[santaIndex][i], bmv2.graph[santaIndex][j] = bmv2.graph[santaIndex][j], bmv2.graph[santaIndex][i]
		})
	}
	pairsCount := bmv2.MaxMatching()

	if pairsCount < bmv2.santaSize {
		assignedSantas := map[int]bool{}
		for _, santaIndex := range bmv2.matchGrand {
			if santaIndex >= 0 {
				assignedSantas[santaIndex] = true
			}
		}
		type ShortFall struct {
			Member types.EventMemberModel
		}
		var santasWithoutGrand []types.EventMemberModel
		var grandsWithoutSanta []types.EventMemberModel

		for santaIndex := 0; santaIndex < bmv2.santaSize; santaIndex++ {
			if !assignedSantas[santaIndex] {
				santaId := santaIndexToId[santaIndex]
				for _, member := range activeEvent.Members {
					if member.Status != types.EventMemberStatusConfirmed {
						continue
					}
					if member.ID == santaId {
						santasWithoutGrand = append(santasWithoutGrand, member)
					}
				}
			}
		}

		for grandIndex, santaIndex := range bmv2.matchGrand {
			if santaIndex == -1 {
				grandId := grandIndexToId[grandIndex]
				for _, member := range activeEvent.Members {
					if member.Status != types.EventMemberStatusConfirmed {
						continue
					}
					if member.ID == grandId {
						grandsWithoutSanta = append(grandsWithoutSanta, member)
					}
				}
			}
		}
		for _, grand := range grandsWithoutSanta {
			slog.Info("Это внук сидит без санты", "name", grand.User.Name, "region", grand.User.Region.Name)
		}
		for _, santa := range santasWithoutGrand {
			slog.Info("Это санта сидит без внука", "name", santa.User.Name, "region", santa.User.Region.Name)
		}
		return types.StandardResponse[types.EventDomain]{},
			types.ExtendAppError(fmt.Sprintf("Не удалось сформировать пары участников, количество участников %d, количество сформированных пар %d", bmv2.santaSize, pairsCount),
				"Не хватило участников для равного распределения", errors.New("not enough members for pairs"), types.ErrBadRequest)
	}

	var memberPairs []types.EventMemberPairModel
	for grandIndex, santaIndex := range bmv2.matchGrand {
		memberPair := types.EventMemberPairModel{
			MemberGiverId:    0,
			MemberReceiverId: 0,
			RegionPairId:     0,
		}
		santaId := santaIndexToId[santaIndex]
		grandId := grandIndexToId[grandIndex]

		for _, member := range activeEvent.Members {
			if member.Status != types.EventMemberStatusConfirmed {
				continue
			}
			if member.ID == grandId {
				memberPair.MemberReceiverId = grandId
				memberPair.MemberReceiver = member
			}
			if member.ID == santaId {
				memberPair.MemberGiverId = grandId
				memberPair.MemberGiver = member
			}
		}
		for _, regionPair := range activeEvent.RegionPairs {
			if regionPair.RegionGiverId == memberPair.MemberGiver.User.RegionId && regionPair.RegionReceiverId == memberPair.MemberReceiver.User.RegionId {
				memberPair.RegionPairId = regionPair.ID
			}
		}
		memberPairs = append(memberPairs, memberPair)
	}
	if err = u.repository.MemberPairTransaction(ctx, activeEvent, memberPairs); err != nil {
		appError := dberrors.Map(err, "Ошибка записи пары участников", "Не удалось записать пары участников после тасовка в бд")
		return types.StandardResponse[types.EventDomain]{}, appError
	}
	return types.StandardResponse[types.EventDomain]{
		Message: "Пары участников записаны",
		Details: types.EventModelToDomain(activeEvent),
	}, nil
}
