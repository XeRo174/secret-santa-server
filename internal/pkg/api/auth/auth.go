package auth

import (
	"errors"
	jwt "github.com/appleboy/gin-jwt/v3"
	"github.com/gin-gonic/gin"
	gojwt "github.com/golang-jwt/jwt/v5"
	"log/slog"
	"secret-santa/internal/pkg/types"
)

const IdentityClaimsId = "id"

func PayloadFunc() func(data any) gojwt.MapClaims {
	return func(data any) gojwt.MapClaims {
		if user, ok := data.(types.UserSelfDomain); ok {
			return gojwt.MapClaims{
				IdentityClaimsId: user.Id,
				"role":           user.Role,
				"name":           user.Name,
			}
		}
		return gojwt.MapClaims{}
	}
}

func IdentityHandler() func(ctx *gin.Context) any {
	return func(ctx *gin.Context) any {
		claims := jwt.ExtractClaims(ctx)

		id, _ := claims[IdentityClaimsId].(float64)
		role, _ := claims["role"].(int)
		name, _ := claims["name"].(string)

		return &types.UserSelfDomain{
			UserDomain: types.UserDomain{Id: uint(id), Name: name, Role: role},
		}
	}
}
func RequireRole(roles []types.UserRole) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		claims := jwt.ExtractClaims(ctx)
		roleFloat, ok := claims["role"].(float64)
		if !ok {
			appError := types.ExtendAppError("", "Нет role в jwt", errors.New("claims role not found"), types.ErrForbidden)
			ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
			slog.Error(appError.Error())
			return
		}
		userRole := int(roleFloat)
		for _, role := range roles {
			if int(role) == userRole {
				ctx.Next()
				return
			}
		}

		appError := types.ExtendAppError("", "Роли пользователя недостаточно для доступа", errors.New("role not enough to access"), types.ErrForbidden)
		ctx.AbortWithStatusJSON(appError.StatusCode, types.ResponseFromAppError(*appError))
		slog.Error(appError.Error())
		return

	}
}
