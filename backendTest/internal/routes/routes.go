package routes

import (
	"backendTest/internal/handlers"

	"github.com/labstack/echo/v4"
)

func RegisterRoutes(e *echo.Echo, h *handlers.AnalyticsHandler) {
	api := e.Group("/api")

	api.GET("/country_revenue", h.GetCountryRevenue)
	api.GET("/top_products", h.GetTopProducts)
	api.GET("/top_regions", h.GetTopRegions)
	api.GET("/monthly_sales/:year", h.GetMonthlySales)
	api.GET("/years", h.GetYears)
}
