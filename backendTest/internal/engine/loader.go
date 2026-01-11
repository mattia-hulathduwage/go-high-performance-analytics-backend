package engine

import (
	"bytes"
	"log"
	"os"
	"runtime"
	"sort"
	"sync"
	"time"
	"unsafe"
)

func unsafeToString(b []byte) string {
	return *(*string)(unsafe.Pointer(&b))
}

func fastFloatRobust(b []byte) float64 {
	var num float64
	var div float64 = 1.0
	var decimals bool
	var negative bool

	for _, c := range b {
		if c >= '0' && c <= '9' {
			digit := float64(c - '0')
			if decimals {
				div *= 10
				num += digit / div
			} else {
				num = num*10 + digit
			}
		} else if c == '.' {
			decimals = true
		} else if c == '-' {
			negative = true
		}
	}

	if negative {
		return -num
	}
	return num
}

func fastInt(b []byte) int32 {
	var n int32
	for _, c := range b {
		if c >= '0' && c <= '9' {
			n = n*10 + int32(c-'0')
		}
	}
	return n
}

func fastDateRobust(b []byte) int32 {
	if len(b) == 0 {
		return 0
	}

	parts := [3]int32{0, 0, 0}
	pIdx := 0

	for _, c := range b {
		if c >= '0' && c <= '9' {
			parts[pIdx] = parts[pIdx]*10 + int32(c-'0')
		} else if c == '-' || c == '/' {
			pIdx++
			if pIdx > 2 {
				break
			}
		}
	}

	var y, m int32

	if parts[0] > 1000 {
		y = parts[0]
		m = parts[1]
	} else if parts[2] > 1000 {
		y = parts[2]
		m = parts[0]
	}

	if y > 0 && m > 0 {
		return y*100 + m
	}
	return 0
}

func LoadColumnar(path string) *ColumnStore {
	start := time.Now()
	log.Println("-- Backend Starting --")

	content, err := os.ReadFile(path)
	if err != nil {
		log.Fatal(err)
	}

	if idx := bytes.IndexByte(content, '\n'); idx != -1 {
		content = content[idx+1:]
	}

	numWorkers := runtime.NumCPU()
	chunkSize := len(content) / numWorkers

	rowCounts := make([]int, numWorkers)
	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(idx, start, end int) {
			defer wg.Done()
			if start > 0 {
				if i := bytes.IndexByte(content[start:], '\n'); i != -1 {
					start += i + 1
				}
			}
			if end < len(content) {
				if i := bytes.IndexByte(content[end:], '\n'); i != -1 {
					end += i + 1
				} else {
					end = len(content)
				}
			}
			if start < end {
				rowCounts[idx] = bytes.Count(content[start:end], []byte{'\n'})
			}
		}(i, i*chunkSize, (i+1)*chunkSize)
	}
	wg.Wait()

	totalRows := 0
	offsets := make([]int, numWorkers)
	curr := 0
	for i, c := range rowCounts {
		offsets[i] = curr
		curr += c
		totalRows += c
	}

	store := &ColumnStore{
		Revenues:   make([]float64, totalRows),
		Dates:      make([]int32, totalRows),
		Quantities: make([]int32, totalRows),
		Stocks:     make([]int32, totalRows),
		CountryIDs: make([]int32, totalRows),
		RegionIDs:  make([]int32, totalRows),
		ProductIDs: make([]int32, totalRows),
	}

	type localDicts struct {
		cMap  map[string]int32
		cList []string
		rMap  map[string]int32
		rList []string
		pMap  map[string]int32
		pList []string
		idsC  []int32
		idsR  []int32
		idsP  []int32
	}
	workerDicts := make([]*localDicts, numWorkers)
	sep := []byte{','}

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func(idx, start, end, writeOffset int) {
			defer wg.Done()

			ld := &localDicts{
				cMap: make(map[string]int32), rMap: make(map[string]int32), pMap: make(map[string]int32),
				idsC: make([]int32, rowCounts[idx]), idsR: make([]int32, rowCounts[idx]), idsP: make([]int32, rowCounts[idx]),
			}
			workerDicts[idx] = ld

			if start > 0 {
				if i := bytes.IndexByte(content[start:], '\n'); i != -1 {
					start += i + 1
				}
			}
			if end < len(content) {
				if i := bytes.IndexByte(content[end:], '\n'); i != -1 {
					end += i + 1
				} else {
					end = len(content)
				}
			}

			chunk := content[start:end]
			pos := 0
			row := 0

			getID := func(m map[string]int32, l *[]string, val []byte) int32 {
				s := unsafeToString(val)
				if id, ok := m[s]; ok {
					return id
				}
				id := int32(len(*l))
				str := string(val)
				*l = append(*l, str)
				m[str] = id
				return id
			}

			for pos < len(chunk) {
				nextPos := bytes.IndexByte(chunk[pos:], '\n')
				if nextPos == -1 {
					nextPos = len(chunk) - pos
				}

				line := chunk[pos : pos+nextPos]
				pos += nextPos + 1

				if len(line) == 0 {
					continue
				}

				var field []byte
				var rest = line
				var found bool
				colIdx := 0

				for {
					if field, rest, found = bytes.Cut(rest, sep); !found {
						field = rest
					}

					switch colIdx {
					case 1:
						store.Dates[writeOffset+row] = fastDateRobust(field)
					case 3:
						ld.idsC[row] = getID(ld.cMap, &ld.cList, field)
					case 4:
						ld.idsR[row] = getID(ld.rMap, &ld.rList, field)
					case 6:
						ld.idsP[row] = getID(ld.pMap, &ld.pList, field)
					case 9:
						store.Quantities[writeOffset+row] = fastInt(field)
					case 10:
						store.Revenues[writeOffset+row] = fastFloatRobust(field)
					case 11:
						store.Stocks[writeOffset+row] = fastInt(field)
					}

					if !found {
						break
					}
					colIdx++
				}
				row++
			}
		}(i, i*chunkSize, (i+1)*chunkSize, offsets[i])
	}
	wg.Wait()

	mergeDict := func(getList func(*localDicts) []string, getIDs func(*localDicts) []int32, globalDict *[]string, globalIDs []int32) {
		defer wg.Done()
		gMap := make(map[string]int32)
		*globalDict = make([]string, 0, 1000)

		remaps := make([][]int32, numWorkers)

		for w := 0; w < numWorkers; w++ {
			localList := getList(workerDicts[w])
			remaps[w] = make([]int32, len(localList))
			for lid, s := range localList {
				if gid, exists := gMap[s]; exists {
					remaps[w][lid] = gid
				} else {
					gid = int32(len(*globalDict))
					*globalDict = append(*globalDict, s)
					gMap[s] = gid
					remaps[w][lid] = gid
				}
			}
		}

		for w := 0; w < numWorkers; w++ {
			localIDs := getIDs(workerDicts[w])
			dest := globalIDs[offsets[w] : offsets[w]+len(localIDs)]
			remap := remaps[w]
			for k, id := range localIDs {
				dest[k] = remap[id]
			}
		}
	}

	wg.Add(3)
	go mergeDict(func(d *localDicts) []string { return d.cList }, func(d *localDicts) []int32 { return d.idsC }, &store.CountryDict, store.CountryIDs)
	go mergeDict(func(d *localDicts) []string { return d.rList }, func(d *localDicts) []int32 { return d.idsR }, &store.RegionDict, store.RegionIDs)
	go mergeDict(func(d *localDicts) []string { return d.pList }, func(d *localDicts) []int32 { return d.idsP }, &store.ProductDict, store.ProductIDs)
	wg.Wait()

	yearSet := make(map[int]bool)
	for _, d := range store.Dates {
		if d > 0 {
			yearSet[int(d/100)] = true
		}
	}
	for y := range yearSet {
		store.Years = append(store.Years, y)
	}
	sort.Ints(store.Years)

	log.Printf("Load Complete. Rows: %d. Time: %v", totalRows, time.Since(start))
	return store
}
