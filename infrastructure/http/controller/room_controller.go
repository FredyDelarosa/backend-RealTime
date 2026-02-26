package controller

import (
	"net/http"
	"rt/application/usecase"

	"github.com/gin-gonic/gin"
)

type RoomController struct {
	createRoomUseCase *usecase.CreateRoomUseCase
	getRoomsUseCase   *usecase.GetRoomsUseCase
}

func NewRoomController(createRoomUseCase *usecase.CreateRoomUseCase, getRoomsUseCase *usecase.GetRoomsUseCase) *RoomController {
	return &RoomController{
		createRoomUseCase: createRoomUseCase,
		getRoomsUseCase:   getRoomsUseCase,
	}
}

type CreateRoomRequest struct {
	Movie       string  `json:"movie" binding:"required"`
	PosterURL   string  `json:"posterUrl"`
	Time        string  `json:"time" binding:"required"`
	Price       float64 `json:"price" binding:"required"`
	Rows        int     `json:"rows" binding:"required,gte=1"`
	SeatsPerRow int     `json:"seatsPerRow" binding:"required,gte=1"`
}

// Create crea una nueva sala con su distribución de asientos.
// @Summary Crear sala
// @Description Crea una sala de cine y genera sus asientos
// @Tags rooms
// @Accept json
// @Produce json
// @Param payload body CreateRoomRequest true "Datos de la sala"
// @Success 201 {object} usecase.CreateRoomOutput
// @Failure 400 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /rooms [post]
func (c *RoomController) Create(ctx *gin.Context) {
	var req CreateRoomRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	output, err := c.createRoomUseCase.Execute(ctx, usecase.CreateRoomInput{
		Movie:       req.Movie,
		PosterURL:   req.PosterURL,
		Time:        req.Time,
		Price:       req.Price,
		Rows:        req.Rows,
		SeatsPerRow: req.SeatsPerRow,
	})
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusCreated, output)
}

// GetAll retorna todas las salas.
// @Summary Listar salas
// @Description Obtiene todas las salas registradas
// @Tags rooms
// @Produce json
// @Success 200 {object} RoomsResponse
// @Failure 500 {object} ErrorResponse
// @Router /rooms [get]
func (c *RoomController) GetAll(ctx *gin.Context) {
	rooms, err := c.getRoomsUseCase.Execute(ctx)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"rooms": rooms})
}

// GetByID retorna una sala por identificador.
// @Summary Obtener sala por ID
// @Description Obtiene el detalle de una sala
// @Tags rooms
// @Produce json
// @Param roomId path string true "ID de la sala"
// @Success 200 {object} RoomResponse
// @Failure 404 {object} ErrorResponse
// @Failure 500 {object} ErrorResponse
// @Router /rooms/{roomId} [get]
func (c *RoomController) GetByID(ctx *gin.Context) {
	roomID := ctx.Param("roomId")
	room, err := c.getRoomsUseCase.GetByID(ctx, roomID)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	if room == nil {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "Sala no encontrada"})
		return
	}

	ctx.JSON(http.StatusOK, room)
}
