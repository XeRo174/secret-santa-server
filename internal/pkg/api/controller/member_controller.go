package controller

import (
	"context"
	"errors"
	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	"log/slog"
	"net/http"
	"secret-santa/internal/pkg/types"
	"secret-santa/internal/pkg/usecase"
	"strconv"
	"time"
)

type MemberController struct {
	usecase usecase.MemberUsecase
	timeout time.Duration
}

func NewMemberController(memberUsecase usecase.MemberUsecase, timeout time.Duration) *MemberController {
	return &MemberController{
		usecase: memberUsecase,
		timeout: timeout,
	}
}

// SignUpEvent
// @Summary - Подача заявки на участие в событии
// @Tags member
// @Accept json
// @Produce json
// @Success 200 {object} types.StandardResponse[types.EventMemberDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/join [post]
func (c *MemberController) SignUpEvent(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	userId, ok := claims["id"].(float64)
	if !ok {
		appError := types.ExtendAppError("", "Нет id в jwt", errors.New("claims id not found"), types.ErrUnauthorized)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.NewMemberParticipation(ctxWT, uint(userId))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)

}

// UserInActive
// @Summary - Получение текущего пользователя как участника активного события
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} types.UserSantaDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/active/me [get]
func (c *MemberController) UserInActive(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	id, ok := claims["id"].(float64)
	if !ok {
		appError := types.ExtendAppError("", "Нет id в jwt", errors.New("claims id not found"), types.ErrUnauthorized)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetUserInActiveEvent(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// MemberAllow
// @Summary - Установить доступ участнику в событии
// @Tags member
// @Accept json
// @Produce json
// @Params member_id path int true "ID участника"
// @Params request body types.EventMemberAllowRequest true "Данные доступа участника"
// @Success 200 {object} types.StandardResponse[types.EventMemberDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/member/:member_id [post]
func (c *MemberController) MemberAllow(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	memberId, parseError := strconv.ParseInt(ctx.Param("member_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	var request types.EventMemberAllowRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.MemberAllow(ctxWT, uint(memberId), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// MemberHandled
// @Summary - Установить участнику статус обработанного в событии
// @Tags member
// @Accept json
// @Produce json
// @Params member_id path int true "ID участника"
// @Success 200 {object} types.StandardResponse[types.EventMemberDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/member/:member_id/handled [post]
func (c *MemberController) MemberHandled(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	memberId, parseError := strconv.ParseInt(ctx.Param("member_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.MemberHandled(ctxWT, uint(memberId))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// CreateReport
// @Summary Создать отчет дарения
// @Tags member
// @Accept multipart/form-data
// @Produce json
// @Param game_name formData string true "Название игры"
// @Param gift_type formData int true "Тип подарка (0 - Steam, 1 - Key, 2 - другое)"
// @Param gift_image formData file true "Изображение подарка"
// @Success 200 {object} types.StandardResponse[types.GiftReportDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/report [post]
func (c *MemberController) CreateReport(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	userId, ok := claims["id"].(float64)
	if !ok {
		appError := types.ExtendAppError("", "Нет id в jwt", errors.New("claims id not found"), types.ErrUnauthorized)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	var request types.GiftReportRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	file, formFileErr := ctx.FormFile("gift_image")
	if formFileErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки файла из формы", formFileErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.CreateReport(ctxWT, uint(userId), request, file)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetReportImage
// @Summary Получить изображение из отчета дарения
// @Tags member
// @Produce octet-stream
// @Param report_id path int true "ID отчета"
// @Success 200 {file} file
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/report/{report_id}/image [get]
func (c *MemberController) GetReportImage(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	userId, ok := claims["id"].(float64)
	if !ok {
		appError := types.ExtendAppError("", "Нет id в jwt", errors.New("claims id not found"), types.ErrUnauthorized)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	reportId, parseError := strconv.ParseInt(ctx.Param("report_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	giftImagePath, appError := c.usecase.GetReportImage(ctxWT, uint(userId), uint(reportId))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.File(giftImagePath)
}

// ConfirmReceived
// @Summary - Подтвердить получение подарков
// @Tags member
// @Accept json
// @Produce json
// @Params member_pair_id path int true "ID пары участников"
// @Success 200 {object} types.StandardResponse[string]
// @Failure 400 {object} types.ErrorResponse
// @Failure 403 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /events/pair/:member_pair_id/confirm [post]
func (c *MemberController) ConfirmReceived(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	userId, ok := claims["id"].(float64)
	if !ok {
		appError := types.ExtendAppError("", "Нет id в jwt", errors.New("claims id not found"), types.ErrUnauthorized)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	memberPairId, parseError := strconv.ParseInt(ctx.Param("member_pair_id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.ConfirmReceived(ctxWT, uint(userId), uint(memberPairId))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}
