package controller

import (
	"net/http"
	"rt/application/usecase"

	"github.com/gin-gonic/gin"
)

type SeatController struct {
	selectSeatUseCase  *usecase.SelectSeatUseCase
	getSeatsUseCase    *usecase.GetSeatsUseCase
	releaseSeatUseCase *usecase.ReleaseSeatUseCase
}

func NewSeatController(
	selectSeatUseCase *usecase.SelectSeatUseCase,
	getSeatsUseCase *usecase.GetSeatsUseCase,
	releaseSeatUseCase *usecase.ReleaseSeatUseCase,
) *SeatController {
	return &SeatController{
		selectSeatUseCase:  selectSeatUseCase,
		getSeatsUseCase:    getSeatsUseCase,
		releaseSeatUseCase: releaseSeatUseCase,
	}
}

type SelectSeatRequest struct {
	SeatID string `json:"seatId" binding:"required"`
	UserID string `json:"userId" binding:"required"`
	RoomID string `json:"roomId" binding:"required"`
}

type ReleaseSeatRequest struct {
	SeatID string `json:"seatId" binding:"required"`
	UserID string `json:"userId" binding:"required"`
	RoomID string `json:"roomId" binding:"required"`
}

// SelectSeat selecciona un asiento para un usuario.
// @Summary Seleccionar asiento
// @Description Marca un asiento como seleccionado para un usuario
// @Tags seats
// @Accept json
// @Produce json
// @Param payload body SelectSeatRequest true "Datos para seleccionar asiento"
// @Success 200 {object} usecase.SelectSeatOutput
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} usecase.SelectSeatOutput
// @Failure 500 {object} ErrorResponse
// @Router /seats/select [post]
func (c *SeatController) SelectSeat(ctx *gin.Context) {
	var req SelectSeatRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.selectSeatUseCase.Execute(ctx, usecase.SelectSeatInput{
		SeatID: req.SeatID,
		UserID: req.UserID,
		RoomID: req.RoomID,
	})

	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !output.Success {
		ctx.JSON(http.StatusConflict, output)
		return
	}

	ctx.JSON(http.StatusOK, output)
}

// GetByRoom lista asientos por sala.
// @Summary Listar asientos por sala
// @Description Obtiene todos los asientos de una sala
// @Tags seats
// @Produce json
// @Param roomId path string true "ID de la sala"
// @Success 200 {object} SeatsResponse
// @Failure 500 {object} ErrorResponse
// @Router /rooms/{roomId}/seats [get]
func (c *SeatController) GetByRoom(ctx *gin.Context) {
	roomID := ctx.Param("roomId")
	seats, err := c.getSeatsUseCase.Execute(ctx, roomID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"seats": seats})
}

// ReleaseSeat libera un asiento previamente seleccionado.
// @Summary Liberar asiento
// @Description Libera un asiento seleccionado por el usuario
// @Tags seats
// @Accept json
// @Produce json
// @Param payload body ReleaseSeatRequest true "Datos para liberar asiento"
// @Success 200 {object} usecase.ReleaseSeatOutput
// @Failure 400 {object} ErrorResponse
// @Failure 409 {object} usecase.ReleaseSeatOutput
// @Failure 500 {object} ErrorResponse
// @Router /seats/release [post]
func (c *SeatController) ReleaseSeat(ctx *gin.Context) {
	var req ReleaseSeatRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.releaseSeatUseCase.Execute(ctx, usecase.ReleaseSeatInput{
		SeatID: req.SeatID,
		UserID: req.UserID,
		RoomID: req.RoomID,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	if !output.Success {
		ctx.JSON(http.StatusConflict, output)
		return
	}

	ctx.JSON(http.StatusOK, output)
}
