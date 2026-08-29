package middleware

import (
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func InitCors(headers ...string) gin.HandlerFunc {
	configCors := cors.DefaultConfig()
	configCors.AllowHeaders = append(configCors.AllowHeaders, headers...)
	configCors.AllowAllOrigins = true
	return cors.New(configCors)
}
