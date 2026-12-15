package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thoufeee/booking-system/handlers"
)

// trainer service routes
func RegisterTrainerServiceRoutes(
	router *gin.RouterGroup,
	handler *handlers.TrainerServiceHandler,
	authMiddleware gin.HandlerFunc,
) {
	services := router.Group("/services")
	services.Use(authMiddleware)

	services.POST("", handler.Create)
	services.GET("", handler.List)
	services.GET("/:id", handler.GetByID)
	services.PUT("/:id", handler.Update)
	services.PATCH("/:id/status", handler.UpdateStatus)
	services.DELETE("/:id", handler.Delete)
}
