package tests

import (
	"backendTest/internal/engine"
	"os"
	"testing"
)

func TestLoadColumnar_Integration(t *testing.T) {
	content := `header_ignore,dates,ignore,country,region,ignore,product,ignore,ignore,quantity,revenue,stock
1,2021-01-01,x,Germany,Hesse,x,ProductA,x,x,10,100.50,50
2,2021-01-02,x,France,Normandy,x,ProductB,x,x,5,50.00,20
3,2021-01-01,x,Germany,Hesse,x,ProductA,x,x,2,20.00,48
`
	tmpfile, err := os.CreateTemp("", "test_data_*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	if _, err := tmpfile.Write([]byte(content)); err != nil {
		t.Fatal(err)
	}
	if err := tmpfile.Close(); err != nil {
		t.Fatal(err)
	}

	store := engine.LoadColumnar(tmpfile.Name())

	if len(store.Revenues) != 3 {
		t.Fatalf("Expected 3 rows, got %d", len(store.Revenues))
	}

	if len(store.CountryDict) != 2 {
		t.Errorf("Expected 2 unique countries (Germany, France), got %d: %v", len(store.CountryDict), store.CountryDict)
	}

	cID := store.CountryIDs[0]
	countryName := store.CountryDict[cID]
	if countryName != "Germany" {
		t.Errorf("Row 0: Expected Germany, got %s", countryName)
	}

	if store.Revenues[0] != 100.50 {
		t.Errorf("Row 0: Expected Revenue 100.50, got %f", store.Revenues[0])
	}

	if store.Dates[0] != 202101 {
		t.Errorf("Row 0: Expected Date 202101, got %d", store.Dates[0])
	}
}

func TestAggregate_Logic(t *testing.T) {
	mockStore := &engine.ColumnStore{
		Dates:      []int32{202107, 202107, 202108, 202201},
		Revenues:   []float64{661.5, 100.0, 200.0, 500.0},
		Quantities: []int32{3, 2, 1, 5},
		Stocks:     []int32{623, 620, 50, 600},

		CountryIDs: []int32{0, 0, 1, 0},
		RegionIDs:  []int32{0, 0, 1, 0},
		ProductIDs: []int32{0, 0, 1, 0},

		CountryDict: []string{"Germany", "France"},
		RegionDict:  []string{"Hesse", "Normandy"},
		ProductDict: []string{"Product_399820", "Product_Other"},
		Years:       []int{2021, 2022},
	}

	data := mockStore.Aggregate(2021)

	foundTargetProduct := false
	for _, p := range data.TopProducts {
		if p.Name == "Product_399820" {
			foundTargetProduct = true
			if p.Value != 2.0 {
				t.Errorf("Product Frequency Error: Expected 2.0 (transactions), got %f. (Check if you are summing Quantity instead of occurrences)", p.Value)
			}
		}
	}
	if !foundTargetProduct {
		t.Error("Product_399820 missing from results")
	}

	foundHesse := false
	for _, r := range data.TopRegions {
		if r.Name == "Hesse" {
			foundHesse = true
			if r.Revenue != 761.5 {
				t.Errorf("Region Revenue Error: Expected 761.5, got %f", r.Revenue)
			}
		}
	}
	if !foundHesse {
		t.Error("Hesse missing from region stats")
	}

	months := data.MonthlySales["2021"]
	if len(months) != 2 {
		t.Errorf("Expected 2 months of data for 2021, got %d", len(months))
	} else {
		foundJuly := false
		for _, m := range months {
			if m.Month == "July" {
				foundJuly = true
				if m.Volume != 761.5 {
					t.Errorf("July Volume Error: Expected 761.5, got %f", m.Volume)
				}
			}
		}
		if !foundJuly {
			t.Error("July missing from MonthlySales")
		}
	}

	dataAll := mockStore.Aggregate(0)

	foundGermany := false
	for _, c := range dataAll.CountryStats {
		if c.Country == "Germany" {
			foundGermany = true
			if c.Revenue != 1261.5 {
				t.Errorf("All-Years Revenue Error: Expected 1261.5, got %f", c.Revenue)
			}
		}
	}
	if !foundGermany {
		t.Error("Germany missing from All-Years stats")
	}
}
