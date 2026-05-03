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

type RegionController struct {
	usecase usecase.RegionUsecase
	timeout time.Duration
}

func NewRegionController(regionUsecase usecase.RegionUsecase, timeout time.Duration) *RegionController {
	return &RegionController{
		usecase: regionUsecase,
		timeout: timeout,
	}
}

// CreateRegion
// @Summary - Создание региона
// @Tags region
// @Accept json
// @Produce json
// @Params request body types.RegionRequest true "Данные региона"
// @Success 200 {object} types.StandardResponse[types.RegionDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /regions [post]
func (c *RegionController) CreateRegion(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.RegionRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.CreateRegion(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetRegion
// @Summary - Получение региона по id
// @Tags region
// @Accept json
// @Produce json
// @Params id path int true "ID региона"
// @Success 200 {object} types.RegionDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /regions/{id} [get]
func (c *RegionController) GetRegion(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetRegionById(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetRegions
// @Summary - Получение списка регионов
// @Tags region
// @Accept json
// @Params filter query types.RegionFilter true "Фильтры регионов"
// @Success 200 {object} types.ListResponse[types.RegionDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /regions [get]
func (c *RegionController) GetRegions(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.RegionFilter
	if bindErr := ctx.ShouldBindQuery(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetRegions(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateRegion
// @Summary - Обновление региона
// @Tags region
// @Accept json
// @Produce json
// @Params id path int true "ID региона"
// @Params request body types.RegionRequest true "Новые данные региона"
// @Success 200 {object} types.StandardResponse[types.RegionDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 409 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /regions/{id} [post]
func (c *RegionController) UpdateRegion(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.RegionRequest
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
	response, appError := c.usecase.UpdateRegion(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// DeleteRegion
// @Summary - Удаление региона
// @Tags region
// @Accept json
// @Produce json
// @Params id path int true "ID региона"
// @Success 200 {object} types.StandardResponse[string]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /regions/{id} [delete]
func (c *RegionController) DeleteRegion(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.DeleteRegion(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}
