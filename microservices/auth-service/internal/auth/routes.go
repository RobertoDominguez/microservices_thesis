package auth

import "github.com/gin-gonic/gin"

func RegisterRoutes(router *gin.Engine, handler *Handler, service *Service) {
	group := router.Group("/api/auth")

	group.POST("/register", handler.Register)
	group.POST("/login", handler.Login)

	protected := group.Group("")
	protected.Use(AuthMiddleware(service))
	protected.GET("/me", handler.Me)
	protected.POST("/logout", handler.Logout)
}