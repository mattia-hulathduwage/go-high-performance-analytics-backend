package main

import (
	"backendTest/internal/engine"
	"backendTest/internal/handlers"
	"backendTest/internal/routes"
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	store := engine.LoadColumnar("./data/transactions.csv")

	analyticsHandler := handlers.NewAnalyticsHandler(store)

	e := echo.New()
	e.Use(middleware.CORS())
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	routes.RegisterRoutes(e, analyticsHandler)

	log.Println("Server starting on :8080")
	e.Start(":8080")
}
