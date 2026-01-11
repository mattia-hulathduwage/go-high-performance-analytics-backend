package models

// DashboardData holds all the calculated stats for the frontend
type DashboardData struct {
	CountryStats   []CountryStat            `json:"country_stats"`
	TopProducts    []TopItem                `json:"top_products"`
	TopRegions     []TopRegion              `json:"top_regions"`
	MonthlySales   map[string][]MonthlyItem `json:"monthly_sales"`
	AvailableYears []int                    `json:"available_years"`
}

type CountryStat struct {
	Country      string  `json:"country"`
	Revenue      float64 `json:"revenue"`
	Transactions int     `json:"transactions"`
}

type TopItem struct {
	Name  string  `json:"product_name"`
	Value float64 `json:"quantity"` // Changed to 'quantity' based on your requirement
	Stock int     `json:"stock_quantity"`
}

type TopRegion struct {
	Name    string  `json:"region"`
	Revenue float64 `json:"revenue"`
	Sold    int     `json:"items_sold"`
}

type MonthlyItem struct {
	Month  string  `json:"month"`
	Volume float64 `json:"sales"`
}
