package handlers

import (
	"backendTest/internal/engine"
	"backendTest/internal/models"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

type AnalyticsHandler struct {
	Store *engine.ColumnStore
}

func NewAnalyticsHandler(store *engine.ColumnStore) *AnalyticsHandler {
	return &AnalyticsHandler{Store: store}
}

func (h *AnalyticsHandler) GetCountryRevenue(c echo.Context) error {
	data := h.Store.Aggregate(0)
	return c.JSON(http.StatusOK, data.CountryStats)
}

func (h *AnalyticsHandler) GetTopProducts(c echo.Context) error {
	data := h.Store.Aggregate(0)
	return c.JSON(http.StatusOK, data.TopProducts)
}

func (h *AnalyticsHandler) GetTopRegions(c echo.Context) error {
	data := h.Store.Aggregate(0)
	return c.JSON(http.StatusOK, data.TopRegions)
}

func (h *AnalyticsHandler) GetMonthlySales(c echo.Context) error {
	yearStr := c.Param("year")
	targetYear, err := strconv.Atoi(yearStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "Invalid year format",
		})
	}

	data := h.Store.Aggregate(targetYear)

	result := data.MonthlySales[yearStr]
	if result == nil {
		result = make([]models.MonthlyItem, 0)
	}

	return c.JSON(http.StatusOK, result)
}

func (h *AnalyticsHandler) GetYears(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string][]int{
		"years": h.Store.Years,
	})
}
