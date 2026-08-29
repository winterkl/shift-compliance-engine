package middleware

import (
	"slices"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/winterkl/shift-compliance-engine/internal/apperrors"
	"github.com/winterkl/shift-compliance-engine/internal/controller/response"
)

func CheckRole(roles []int) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		if isDebugMode {
			ctx.Next()
			return
		}

		if strings.Contains(ctx.Request.URL.Path, "select") {
			ctx.Next()
			return
		}

		if !slices.Contains(roles, MustGetUser(ctx).RoleID) {
			response.SendForbiddenV2(ctx, (*apperrors.AccessDenied)(nil))
			return
		}

		// Продолжить выполнение
		ctx.Next()
	}
}
