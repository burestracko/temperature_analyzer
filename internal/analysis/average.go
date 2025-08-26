package analysis

import (
	"sync"
	"temperature_analysis/internal/data"
)

func CalculateCityAverages(temperatures []data.TemperatureRecord) map[string]float64 {
	cityTotals := make(map[string]float64)
	cityCounts := make(map[string]int)

	var mu sync.Mutex // Protect access to maps

	var wg sync.WaitGroup
	wg.Add(len(temperatures))

	for _, record := range temperatures {
		go func(record data.TemperatureRecord) {
			defer wg.Done()
			mu.Lock()
			cityTotals[record.City] += record.Temperature
			cityCounts[record.City]++
			mu.Unlock()
		}(record)
	}

	wg.Wait()

	cityAverages := make(map[string]float64)
	for city, total := range cityTotals {
		cityAverages[city] = total / float64(cityCounts[city])
	}
	return cityAverages
}
