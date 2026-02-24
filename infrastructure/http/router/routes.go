package router

import (
	"rt/infrastructure"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRoutes(r *gin.Engine, container *infrastructure.Container) {
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	api := r.Group("/api/v1")

	api.GET("/rooms", container.RoomController.GetAll)
	api.GET("/rooms/:roomId", container.RoomController.GetByID)
	api.POST("/rooms", container.RoomController.Create)

	api.GET("/rooms/:roomId/seats", container.SeatController.GetByRoom)
	api.POST("/seats/select", container.SeatController.SelectSeat)
	api.POST("/seats/release", container.SeatController.ReleaseSeat)

	r.GET("/ws", container.WebSocketController.HandleWebSocket)

	api.GET("/rooms/:roomId/status", container.WebSocketController.GetRoomStatus)
}
