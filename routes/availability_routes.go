package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thoufeee/booking-system/handlers"
)

// availablity routes
func RegisterAvailabilityRoutes(
	router *gin.RouterGroup,
	handler *handlers.AvailabilityHandler,
	authMiddleware gin.HandlerFunc,
) {
	availability := router.Group("/availability")
	availability.Use(authMiddleware)

	// Recurring availability rules
	availability.POST("/rules", handler.CreateRule)
	availability.GET("/rules", handler.ListRules)
	availability.PUT("/rules/:rule_id", handler.UpdateRule)

	// Date-specific exceptions
	availability.POST("/rules/:rule_id/exceptions", handler.CreateException)
	availability.GET("/rules/:rule_id/exceptions", handler.ListExceptions)
	availability.DELETE(
		"/rules/:rule_id/exceptions/:exception_id",
		handler.DeleteException,
	)

	// Actual generated sessions
	availability.POST("/generate", handler.GenerateSlots)
	availability.GET("/slots", handler.ListSlots)
}
