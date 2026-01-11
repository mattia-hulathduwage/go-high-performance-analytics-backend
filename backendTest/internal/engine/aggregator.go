package engine

import (
	"backendTest/internal/models"
	"fmt"
	"math"
	"runtime"
	"sort"
	"sync"
	"sync/atomic"
	"unsafe"
)

var monthNames = [...]string{
	"", "January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

func addFloat64(val *float64, delta float64) {
	for {
		old := math.Float64frombits(atomic.LoadUint64((*uint64)(unsafe.Pointer(val))))
		newVal := old + delta
		if atomic.CompareAndSwapUint64((*uint64)(unsafe.Pointer(val)), math.Float64bits(old), math.Float64bits(newVal)) {
			break
		}
	}
}

func (cs *ColumnStore) Aggregate(targetYear int) *models.DashboardData {
	numProds := len(cs.ProductDict)
	numRegs := len(cs.RegionDict)
	numCountries := len(cs.CountryDict)

	prodSold := make([]int64, numProds)
	prodStock := make([]int64, numProds)
	regRev := make([]float64, numRegs)
	regSold := make([]int64, numRegs)
	ctryRev := make([]float64, numCountries)
	ctryTx := make([]int64, numCountries)

	numWorkers := runtime.NumCPU()
	chunkSize := len(cs.Dates) / numWorkers

	monthPartial := make([]map[int32]float64, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		monthPartial[i] = make(map[int32]float64)
		wg.Add(1)

		go func(idx int) {
			defer wg.Done()
			start := idx * chunkSize
			end := start + chunkSize
			if idx == numWorkers-1 {
				end = len(cs.Dates)
			}

			localMonths := monthPartial[idx]

			dates := cs.Dates
			revs := cs.Revenues
			qtys := cs.Quantities
			stks := cs.Stocks
			idsP := cs.ProductIDs
			idsR := cs.RegionIDs
			idsC := cs.CountryIDs

			for j := start; j < end; j++ {
				d := dates[j]
				year := int(d / 100)
				if targetYear != 0 && year != targetYear {
					continue
				}

				rev := revs[j]
				qty := int64(qtys[j])
				pid := idsP[j]
				rid := idsR[j]
				cid := idsC[j]

				atomic.AddInt64(&prodSold[pid], 1)

				atomic.StoreInt64(&prodStock[pid], int64(stks[j]))

				addFloat64(&regRev[rid], rev)
				atomic.AddInt64(&regSold[rid], qty)

				addFloat64(&ctryRev[cid], rev)
				atomic.AddInt64(&ctryTx[cid], 1)

				if targetYear != 0 {
					localMonths[d] += rev
				}
			}
		}(i)
	}
	wg.Wait()

	data := &models.DashboardData{
		CountryStats:   make([]models.CountryStat, 0),
		TopProducts:    make([]models.TopItem, 0),
		TopRegions:     make([]models.TopRegion, 0),
		MonthlySales:   make(map[string][]models.MonthlyItem),
		AvailableYears: cs.Years,
	}

	for i, r := range ctryRev {
		if r > 0 {
			data.CountryStats = append(data.CountryStats, models.CountryStat{
				Country: cs.CountryDict[i], Revenue: r, Transactions: int(ctryTx[i]),
			})
		}
	}
	sort.Slice(data.CountryStats, func(i, j int) bool { return data.CountryStats[i].Revenue > data.CountryStats[j].Revenue })

	for i, count := range prodSold {
		if count > 0 {
			data.TopProducts = append(data.TopProducts, models.TopItem{
				Name:  cs.ProductDict[i],
				Value: float64(count),
				Stock: int(prodStock[i]),
			})
		}
	}
	sort.Slice(data.TopProducts, func(i, j int) bool { return data.TopProducts[i].Value > data.TopProducts[j].Value })
	if len(data.TopProducts) > 20 {
		data.TopProducts = data.TopProducts[:20]
	}

	for i, r := range regRev {
		if r > 0 {
			data.TopRegions = append(data.TopRegions, models.TopRegion{
				Name: cs.RegionDict[i], Revenue: r, Sold: int(regSold[i]),
			})
		}
	}
	sort.Slice(data.TopRegions, func(i, j int) bool { return data.TopRegions[i].Revenue > data.TopRegions[j].Revenue })
	if len(data.TopRegions) > 30 {
		data.TopRegions = data.TopRegions[:30]
	}

	if targetYear != 0 {
		merged := make(map[int]float64)
		for _, m := range monthPartial {
			for k, v := range m {
				merged[int(k)] += v
			}
		}

		keys := make([]int, 0)
		for k := range merged {
			keys = append(keys, k)
		}
		sort.Ints(keys)

		monthList := make([]models.MonthlyItem, 0)
		for _, dateInt := range keys {
			m := dateInt % 100
			if m >= 1 && m <= 12 {
				monthList = append(monthList, models.MonthlyItem{
					Month: monthNames[m], Volume: merged[dateInt],
				})
			}
		}
		yearStr := fmt.Sprintf("%d", targetYear)
		data.MonthlySales[yearStr] = monthList
	}

	return data
}
