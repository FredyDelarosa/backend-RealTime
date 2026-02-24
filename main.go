// @title RT API
// @version 1.0
// @description API para gestión de salas y asientos de cine en tiempo real.
// @BasePath /api/v1
// @schemes http
package main

import (
	"log"
	"rt/core/config"
	"rt/core/database"
	_ "rt/docs"
	"rt/infrastructure"
	"rt/infrastructure/http/router"

	"github.com/gin-gonic/gin"
)

func main() {
	appConfig, err := config.Load()
	if err != nil {
		log.Fatal("Error cargando configuración:", err)
	}

	db, err := database.NewMySQLConnection(appConfig.Database)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	log.Println("Conectado a MySQL exitosamente")

	container := infrastructure.NewContainer(db)

	go container.WebSocketHub.Run()

	r := gin.Default()
	router.SetupRoutes(r, container)

	log.Printf("Servidor corriendo en :%s", appConfig.Server.Port)
	r.Run(":" + appConfig.Server.Port)
}
