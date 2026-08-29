package middleware

import (
	"errors"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
	"github.com/winterkl/shift-compliance-engine/internal/domain"
	http_utils "github.com/winterkl/shift-compliance-engine/pkg/utils/http"
)

const userKey = "user"

func ValidToken(oauthUc domain.OAuth) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		if isDebugMode {
			ctx.Next()
			return
		}

		token, err := http_utils.GetTokenFromHeader(ctx)
		if err != nil {
			response.SendUnauthorizedV2(ctx, err)
			return
		}

		isValid, err := oauthUc.ValidateUserToken(ctx, token)
		if err != nil {
			response.SendUnauthorizedV2(ctx, err)
			return
		}
		if !isValid {
			response.SendUnauthorizedV2(ctx, (*apperrors.ErrInvalidAccessToken)(nil))
			return
		}

		// Провалидировать и получить информацию от сервиса авторизации
		oauthUserData, err := oauthUc.GetUserTokenData(ctx, token)
		if err != nil {
			response.SendUnauthorizedV2(ctx, err)
			return
		}
		// Ищем пользователя в нашей базе
		user, err := oauthUc.GetUserIdentity(ctx, oauthUserData["login"].(string))
		if err != nil {
			if errEnf, ok := errors.AsType[*apperrors.EmployeeNotFound](err); ok {
				response.SendUnauthorizedV2(ctx, errEnf)
				return
			}
			response.SendInternalServerError(ctx, err)
		}
		ctx.Set(userKey, user)
		// Продолжить выполнение
		ctx.Next()
	}
}

func MustGetUser(ctx *gin.Context) *domain.UserIdentity {
	return new(ctx.Value(userKey).(domain.UserIdentity))
}
