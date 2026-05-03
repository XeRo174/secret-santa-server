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

type UserController struct {
	usecase usecase.UserUsecase
	timeout time.Duration
}

func NewUserController(userUsecase usecase.UserUsecase, timeout time.Duration) *UserController {
	return &UserController{
		usecase: userUsecase,
		timeout: timeout,
	}
}

// Login
// @Summary - Аутентификация пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserLoginRequest true "Данные аутентификации"
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /login [post]
func (c *UserController) Login(ctx *gin.Context) (any, error) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.UserLoginRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return nil, appError
	}
	response, appError := c.usecase.Login(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return nil, appError
	}
	//ctx.JSON(http.StatusOK, response)
	return response, nil
}

// Registration
// @Summary - Регистрация пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserRegistrationRequest true "Данные нового пользователя"
// @Success 200 {object} types.StandardResponse[string]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /registration [post]
func (c *UserController) Registration(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var request types.UserRegistrationRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.Registration(ctxWT, request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetUser
// @Summary - Получение пользователя по id
// @Tags user
// @Accept json
// @Produce json
// @Param id path int true "ID пользователя"
// @Success 200 {object} types.UserStaffDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /users/{id} [get]
func (c *UserController) GetUser(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetUserById(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// GetUsers
// @Summary - Получение списка пользователей
// @Tags user
// @Accept json
// @Produce json
// @Params filter query types.UserFilter true "Фильтры пользователей"
// @Success 200 {object} types.ListResponse[types.UserStaffDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 400 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /users [get]
func (c *UserController) GetUsers(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var filter types.UserFilter
	if bindErr := ctx.ShouldBindQuery(&filter); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки параметров запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.GetUsers(ctxWT, filter)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// Me
// @Summary - Получение текущего пользователя
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} types.UserSelfDomain
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /users/me [get]
func (c *UserController) Me(ctx *gin.Context) {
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
	response, appError := c.usecase.GetAuthUser(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateUser
// @Summary - Обновление профиля пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserUpdateProfileRequest true "Данные пользователя"
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/profile [post]
func (c *UserController) UpdateUser(ctx *gin.Context) {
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
	var request types.UserUpdateProfileRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateUserProfile(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateUserPassword
// @Summary - Обновление пароля пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserUpdatePasswordRequest true "Данные паролей"
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/password [post]
func (c *UserController) UpdateUserPassword(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	id := claims["id"].(float64)
	var request types.UserUpdatePasswordRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateUserPassword(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// UpdateUserRole
// @Summary - Обновление роли пользователя админом
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserUpdateRoleRequest true "Данные роли"
// @Success 200 {object} types.StandardResponse[types.UserStaffDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/{id}/role [post]
func (c *UserController) UpdateUserRole(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	id, parseError := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if parseError != nil {
		appError := types.ExtendAppError("", "Неверные данные запроса", parseError, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(http.StatusBadRequest, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	var request types.UserUpdateRoleRequest
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.UpdateUserRole(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// ConnectSteam
// @Summary - Подключение steam пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params request body types.UserSteamConnecting true "Ссылка на steam"
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/steam [post]
func (c *UserController) ConnectSteam(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	id := claims["id"].(float64)
	var request types.UserSteamConnecting
	if bindErr := ctx.ShouldBind(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.ConnectSteam(ctxWT, uint(id), request.SteamLink)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// ConnectTG
// @Summary - Callback функция подключение телеграм пользователя
// @Tags user
// @Accept json
// @Produce json
// @Params tg query types.UserTGConnecting true "Данные телеграмма"
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/tg [post]
func (c *UserController) ConnectTG(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	id := claims["id"].(float64)
	var request types.UserTGConnecting
	if bindErr := ctx.ShouldBindJSON(&request); bindErr != nil {
		appError := types.ExtendAppError("", "Ошибка обработки тела запроса", bindErr, types.ErrBadRequest)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	response, appError := c.usecase.ConnectTG(ctxWT, uint(id), request)
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}

// RemoveTG
// @Summary - Функция отвязки телеграм пользователя
// @Tags user
// @Accept json
// @Produce json
// @Success 200 {object} types.StandardResponse[types.UserSelfDomain]
// @Failure 400 {object} types.ErrorResponse
// @Failure 404 {object} types.ErrorResponse
// @Failure 500 {object} types.ErrorResponse
// @Router /user/tg/remove [post]
func (c *UserController) RemoveTG(ctx *gin.Context) {
	ctxWT, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	claims := jwt.ExtractClaims(ctx)
	id := claims["id"].(float64)
	response, appError := c.usecase.RemoveTG(ctxWT, uint(id))
	if appError != nil {
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return
	}
	ctx.JSON(http.StatusOK, response)
}
