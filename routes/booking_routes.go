package routes

import (
	"github.com/gin-gonic/gin"
	"github.com/thoufeee/booking-system/handlers"
)

// booking routes
func RegisterBookingRoutes(
	router *gin.RouterGroup,
	handler *handlers.BookingHandler,
	authMiddleware gin.HandlerFunc,
) {
	bookings := router.Group("/bookings")
	bookings.Use(authMiddleware)
	{
		bookings.POST("", handler.CreateMonthlyBooking)
		bookings.GET("/my", handler.ListUserBookings)
		bookings.GET("/trainer", handler.ListTrainerBookings)
	}
}
