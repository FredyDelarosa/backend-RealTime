package controller

import (
	"net/http"
	wsinfra "rt/infrastructure/websocket"

	"github.com/gin-gonic/gin"
	ws "github.com/gorilla/websocket"
)

type WebSocketController struct {
	hub      *wsinfra.Hub
	upgrader ws.Upgrader
}

func NewWebSocketController(hub *wsinfra.Hub) *WebSocketController {
	return &WebSocketController{
		hub: hub,
		upgrader: ws.Upgrader{
			CheckOrigin: func(r *http.Request) bool {
				return true
			},
			ReadBufferSize:  1024,
			WriteBufferSize: 1024,
		},
	}
}

// HandleWebSocket maneja las conexiones WebSocket
// @Summary Conectar WebSocket
// @Description Establece conexión WebSocket para eventos en tiempo real por sala
// @Tags websocket
// @Produce json
// @Param roomId query string true "ID de la sala"
// @Param userId query string true "ID del usuario"
// @Success 101 {string} string "Switching Protocols"
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /ws [get]
func (c *WebSocketController) HandleWebSocket(ctx *gin.Context) {
	roomID := ctx.Query("roomId")
	userID := ctx.Query("userId")

	if roomID == "" || userID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Se requieren roomId y userId",
		})
		return
	}

	conn, err := c.upgrader.Upgrade(ctx.Writer, ctx.Request, nil)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{
			"error": "No se pudo establecer conexión WebSocket",
		})
		return
	}

	client := &wsinfra.Client{
		ID:     userID,
		RoomID: roomID,
		Hub:    c.hub,
		Conn:   conn,
		Send:   make(chan wsinfra.Message, 256),
	}

	c.hub.Register <- client

	go client.WritePump()
	go client.ReadPump()
}

// GetRoomStatus (opcional) - Obtiene estado de la sala via REST
// @Summary Estado WebSocket de sala
// @Description Retorna usuarios activos conectados por WebSocket en una sala
// @Tags websocket
// @Produce json
// @Param roomId path string true "ID de la sala"
// @Success 200 {object} RoomStatusResponse
// @Router /rooms/{roomId}/status [get]
func (c *WebSocketController) GetRoomStatus(ctx *gin.Context) {
	roomID := ctx.Param("roomId")

	clients := c.hub.GetRoomClients(roomID)

	ctx.JSON(http.StatusOK, gin.H{
		"roomId":      roomID,
		"activeUsers": len(clients),
		"users":       clients,
	})
}
