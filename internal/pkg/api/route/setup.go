package route

import (
	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/appleboy/gin-jwt/v3/core"
	"github.com/gin-gonic/gin"
	"github.com/go-viper/mapstructure/v2"
	gojwt "github.com/golang-jwt/jwt/v5"
	"log/slog"
	"net/http"
	"secret-santa/internal/pkg/api/auth"
	"secret-santa/internal/pkg/api/controller"
	"secret-santa/internal/pkg/bootstrap"
	"secret-santa/internal/pkg/repository"
	"secret-santa/internal/pkg/types"
	"secret-santa/internal/pkg/usecase"
	"strconv"
	"time"
)

func SetupRoute(engine *gin.Engine, app *bootstrap.Application, timeout time.Duration) {
	apiPrefix := "/api/v1"

	group := engine.Group(apiPrefix)

	regionRepository := repository.NewRegionRepository(app.Database)
	userRepository := repository.NewUserRepository(app.Database)
	eventRepository := repository.NewEventRepository(app.Database)
	memberRepository := repository.NewMemberRepository(app.Database)

	regionUsecase := usecase.NewRegionUsecase(regionRepository)
	userUsecase := usecase.NewUserUsecase(userRepository, regionRepository, app.Config)
	eventUsecase := usecase.NewEventUsecase(eventRepository)
	memberUsecase := usecase.NewMemberRepository(memberRepository, userRepository, eventRepository, app.Config)

	regionController := controller.NewRegionController(*regionUsecase, timeout)
	userController := controller.NewUserController(*userUsecase, timeout)
	eventController := controller.NewEventController(*eventUsecase, timeout)
	memberController := controller.NewMemberController(*memberUsecase, timeout)

	initParams := &jwt.GinJWTMiddleware{
		Realm:           app.Environment.Realm,
		Key:             []byte(app.Environment.JWTSecret),
		Timeout:         time.Hour,
		MaxRefresh:      time.Hour,
		IdentityKey:     auth.IdentityClaimsId,
		PayloadFunc:     auth.PayloadFunc(),
		IdentityHandler: auth.IdentityHandler(),
		Authenticator: func(ctx *gin.Context) (any, error) {
			var raw map[string]any
			if bindErr := ctx.ShouldBindJSON(&raw); bindErr != nil {
				return nil, jwt.ErrMissingLoginValues
			}
			if _, ok := raw["id"]; ok {
				slog.Info("tgLogin raw", "data", raw)
				var tgRequest types.UserTGConnecting
				if idStr, ok := raw["id"].(string); ok {
					if id, err := strconv.ParseInt(idStr, 10, 64); err == nil {
						tgRequest.Id = id
					}
				} else if idFloat, ok := raw["id"].(float64); ok {
					tgRequest.Id = int64(idFloat)
				}

				if authStr, ok := raw["auth_date"].(string); ok {
					if authDate, err := strconv.ParseInt(authStr, 10, 64); err == nil {
						tgRequest.AuthDate = authDate
					}
				} else if authFloat, ok := raw["auth_date"].(float64); ok {
					tgRequest.AuthDate = int64(authFloat)
				}

				// Остальные строковые поля
				if v, ok := raw["first_name"].(string); ok {
					tgRequest.FirstName = v
				}
				if v, ok := raw["last_name"].(string); ok {
					tgRequest.LastName = v
				}
				if v, ok := raw["username"].(string); ok {
					tgRequest.Username = v
				}
				if v, ok := raw["photo_url"].(string); ok {
					tgRequest.PhotoUrl = v
				}
				if v, ok := raw["hash"].(string); ok {
					tgRequest.Hash = v
				}
				slog.Info("tgLogin parsed",
					"id", tgRequest.Id,
					"auth_date", tgRequest.AuthDate,
					"username", tgRequest.Username,
					"hash", tgRequest.Hash,
				)
				tgResponse, appError := userUsecase.TGLogin(ctx, tgRequest)
				if appError != nil {
					return nil, jwt.ErrFailedAuthentication
				}
				return tgResponse.Details, nil
			}
			var loginRequest types.UserLoginRequest
			if err := mapstructure.Decode(raw, &loginRequest); err != nil {
				return nil, jwt.ErrMissingLoginValues
			}
			response, appError := userUsecase.Login(ctx, loginRequest)
			if appError != nil {
				return nil, jwt.ErrFailedAuthentication
			}
			return response.Details, nil
		},
		Authorizer: func(ctx *gin.Context, data any) bool {
			return true
		},
		Unauthorized: func(ctx *gin.Context, code int, message string) {
			// todo Может быть, есть возможность изменить message, сейчас оно на английском
			ctx.JSON(code, types.ErrorResponse{
				AppErrorCode: types.ErrUnauthorized.AppErrorCode,
				Message:      message,
			})
		},
		LoginResponse: func(ctx *gin.Context, token *core.Token) {
			claims, err := gojwt.Parse(token.AccessToken, func(token *gojwt.Token) (any, error) {
				return []byte(app.Environment.JWTSecret), nil
			})
			if err != nil || !claims.Valid {
				claimsMap := jwt.ExtractClaims(ctx)
				ctx.JSON(http.StatusOK, gin.H{
					"access_token":  token.AccessToken,
					"refresh_token": token.RefreshToken,
					"expires_at":    token.ExpiresAt,
					"id":            claimsMap[auth.IdentityClaimsId],
					"role":          claimsMap["role"],
					"name":          claimsMap["name"],
				})
				return
			}
			mapClaims := claims.Claims.(gojwt.MapClaims)
			http.SetCookie(ctx.Writer, &http.Cookie{
				Name:     "access_token",
				Value:    token.AccessToken,
				Path:     "/",
				Domain:   app.Environment.CookieDomain,
				MaxAge:   int(time.Hour.Seconds()),
				Secure:   app.Environment.IsSecure,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})
			http.SetCookie(ctx.Writer, &http.Cookie{
				Name:     "refresh_token",
				Value:    token.RefreshToken,
				Path:     "/",
				Domain:   app.Environment.CookieDomain,
				MaxAge:   int((time.Hour * 24 * 14).Seconds()),
				Secure:   app.Environment.IsSecure,
				HttpOnly: true,
				SameSite: http.SameSiteLaxMode,
			})

			ctx.JSON(http.StatusOK, gin.H{
				"access_token":  token.AccessToken,
				"refresh_token": token.RefreshToken,
				"expires_at":    token.ExpiresAt,
				"id":            mapClaims[auth.IdentityClaimsId],
				"role":          mapClaims["role"],
				"name":          mapClaims["name"],
			})
		},
		TokenLookup:   "header: Authorization, cookie:access_token",
		TokenHeadName: "Bearer",
		TimeFunc:      time.Now,
	}
	authMiddleware, err := jwt.New(initParams)
	if err != nil {
		slog.Error("Ошибка настройки авторизации", "err", err)
		panic(err)
	}
	if errInit := authMiddleware.MiddlewareInit(); errInit != nil {
		slog.Error("ошибка настройки middleware", "err", err)
		panic(errInit)
	}

	//Общая группа аутентифицированных пользователей
	protected := group.Group("")
	protected.Use(authMiddleware.MiddlewareFunc())

	//Группа пользователей с ролью Эльф и выше
	elfGroup := protected.Group("")
	elfGroup.Use(auth.RequireRole([]types.UserRole{types.UserRoleElf, types.UserRoleAdmin}))

	//Группа пользователей с ролью админа
	adminGroup := protected.Group("")
	adminGroup.Use(auth.RequireRole([]types.UserRole{types.UserRoleAdmin}))

	group.GET("/regions", regionController.GetRegions)
	elfGroup.GET("/regions/:id", regionController.GetRegion)
	elfGroup.POST("/regions", regionController.CreateRegion)
	adminGroup.POST("/regions/:id", regionController.UpdateRegion)
	adminGroup.DELETE("/regions/:id", regionController.DeleteRegion)

	group.GET("/events", eventController.GetEvents)
	group.GET("/events/active", eventController.GetActive)
	elfGroup.GET("/events/:id", eventController.GetEvent)
	adminGroup.POST("/events", eventController.CreateEvent)
	adminGroup.POST("/events/:id", eventController.UpdateEvent)
	adminGroup.DELETE("/events/:id", eventController.DeleteEvent)

	adminGroup.POST("/events/:id/region", eventController.CreateRegionPair)
	adminGroup.POST("/events/:id/region/:region_pair_id", eventController.UpdateRegionPair)
	adminGroup.DELETE("/events/:id/region/:region_pair_id", eventController.DeleteRegionPair)

	adminGroup.POST("/events/:id/registration", eventController.EventRegistration)
	adminGroup.POST("/events/:id/processing", eventController.EventProcessing)
	adminGroup.POST("/events/:id/start", eventController.EventStart)
	adminGroup.POST("/events/:id/stop", eventController.EventStop)
	adminGroup.POST("/events/:id/reset", eventController.EventReset) //todo Тесты. Обработчик для сброса статуса события

	protected.POST("/events/join", memberController.SignUpEvent)
	protected.GET("/events/active/me", memberController.UserInActive)
	adminGroup.POST("/events/member/:member_id", memberController.MemberAllow)
	adminGroup.POST("/events/member/:member_id/handled", memberController.MemberHandled)
	protected.POST("/events/report", memberController.CreateReport)
	protected.GET("/events/report/:report_id/image", memberController.GetReportImage)
	protected.POST("/events/pair/:member_pair_id/confirm", memberController.ConfirmReceived)

	adminGroup.POST("/events/shuffle", eventController.EventShuffle)

	group.POST("/logout", func(ctx *gin.Context) {
		ctx.SetCookie("access_token", "", -1, "/", app.Environment.CookieDomain, false, true)
		ctx.SetCookie("refresh_token", "", -1, "/", app.Environment.CookieDomain, false, true)
	})
	group.POST("/login", authMiddleware.LoginHandler)
	group.POST("/registration", userController.Registration)

	elfGroup.GET("/users", userController.GetUsers)
	elfGroup.GET("/users/:id", userController.GetUser)
	protected.GET("/users/me", userController.Me)

	protected.POST("/users/profile", userController.UpdateUser)
	protected.POST("/users/password", userController.UpdateUserPassword)
	protected.POST("/users/steam", userController.ConnectSteam)
	protected.POST("/users/tg", userController.ConnectTG)
	protected.POST("/users/tg/remove", userController.RemoveTG)

	adminGroup.POST("/users/:id/role", userController.UpdateUserRole)
}
