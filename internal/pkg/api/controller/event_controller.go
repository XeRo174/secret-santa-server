package controller

import (
	"context"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"secret-santa/internal/pkg/types"
	"secret-santa/internal/pkg/usecase"
	"strconv"
	"time"
)

type EventController struct {
	usecase usecase.EventUsecase
	timeout time.Duration
}

func NewEventController(usecase usecase.EventUsecase, timeout time.Duration) *EventController {
	return &EventController{
		usecase: usecase,
		timeout: timeout,
	}
}

//--CRUD

// CreateEvent
// @Summary - Создание события
// @Tags event
// @Accept json
// @Produce json
// @Params request body types.EventRequest true "Данные события"
// @Success 200 {object} types.StandardResponse[types.EventShortDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events [post]
func (c *EventController) CreateEvent(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.EventRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.CreateEvent(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetEvent
// @Summary - Получение события по id
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.EventDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id} [get]
func (c *EventController) GetEvent(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetEventById(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetActive
// @Summary - Получение активного события
// @Tags event
// @Accept json
// @Produce json
// @Success 200 {object} types.EventPublicDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/active [get]
func (c *EventController) GetActive(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, appError := c.usecase.GetActiveEvent(ctxWT)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetEvents
// @Summary - Получение списка событий
// @Tags event
// @Accept json
// @Params filter query types.RegionFilter true "Фильтры событий"
// @Success 200 {object} types.ListResponse[types.EventShortDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events [get]
func (c *EventController) GetEvents(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.EventFilter
	if bindErr := ctx.ShouldBindQuery(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetEvents(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateEvent
// @Summary - Обновление события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Params request body types.EventRequest true "Новые данные события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id} [post]
func (c *EventController) UpdateEvent(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.EventRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEvent(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// DeleteEvent
// @Summary - Обновление события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[string]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id} [delete]
func (c *EventController) DeleteEvent(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.DeleteEvent(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

//--REGION PAIRS

// CreateRegionPair
// @Summary - Создание пары регионов события
// @Tags region_pair
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Params request body types.EventRegionPairRequest true "Данные пары регионов события"
// @Success 200 {object} types.StandardResponse[types.EventRegionPairPublicDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/region [post]
func (c *EventController) CreateRegionPair(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.EventRegionPairRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.CreateEventRegionPair(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateRegionPair
// @Summary - Обновление пары регионов события
// @Tags region_pair
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Params region_pair_id path int true "ID пары регионов"
// @Params request body types.EventRegionPairRequest true "Данные пары регионов события"
// @Success 200 {object} types.StandardResponse[types.EventRegionPairPublicDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/region/{region_pair_id} [post]
func (c *EventController) UpdateRegionPair(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.EventRegionPairRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	regionPairId, parseError := strconv.ParseInt(ctx.Param("region_pair_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventRegionPair(ctxWT, uint(eventId), uint(regionPairId), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// DeleteRegionPair
// @Summary - Удаление пары регионов события
// @Tags region_pair
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Params region_pair_id path int true "ID пары регионов"
// @Success 200 {object} types.StandardResponse[string]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/region/{region_pair_id} [delete]
func (c *EventController) DeleteRegionPair(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	regionPairId, parseError := strconv.ParseInt(ctx.Param("region_pair_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.DeleteEventRegionPair(ctxWT, uint(eventId), uint(regionPairId))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

//-- EVENT STATUS

// EventRegistration
// @Summary - Открытие регистрации события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/registration [post]
func (c *EventController) EventRegistration(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventStatus(ctxWT, uint(eventId), types.EventStatusRegistration)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// EventProcessing
// @Summary - Закрытие регистрации и начало обработки события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/processing [post]
func (c *EventController) EventProcessing(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventStatus(ctxWT, uint(eventId), types.EventStatusProcessing)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// EventStart
// @Summary - Запуск события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/start [post]
func (c *EventController) EventStart(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventStatus(ctxWT, uint(eventId), types.EventStatusStarted)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// EventStop
// @Summary - Завершение события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/stop [post]
func (c *EventController) EventStop(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventStatus(ctxWT, uint(eventId), types.EventStatusStopped)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// EventReset
// @Summary - Сброс статус события
// @Tags event
// @Accept json
// @Produce json
// @Params id path int true "ID события"
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/{id}/reset [post]
func (c *EventController) EventReset(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	eventId, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateEventStatus(ctxWT, uint(eventId), types.EventStatusCreated)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// -- SHUFFLE

// EventShuffle
// @Summary - Тасовка участников события
// @Tags event
// @Accept json
// @Produce json
// @Success 200 {object} types.StandardResponse[types.EventDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/shuffle [post]
func (c *EventController) EventShuffle(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	response, appError := c.usecase.Shuffle(ctxWT)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}
