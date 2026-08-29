package middleware

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Recovery(ctx *gin.Context, err any) {
	_ = ctx.Error(errors.New(fmt.Sprintf("%v", err)))
	ctx.AbortWithStatus(http.StatusInternalServerError)
}
