package analysis

import (
	"sync"
	"temperature_analysis/internal/data"
)

type CountryExtremes struct {
	Min data.TemperatureRecord
	Max data.TemperatureRecord
}

func FindCountryExtremes(temperatures []data.TemperatureRecord, cities map[string]string) map[string]CountryExtremes {
	countryExtremes := make(map[string]CountryExtremes)
	var mu sync.Mutex // Protect access to the map

	var wg sync.WaitGroup
	wg.Add(len(temperatures))

	for _, record := range temperatures {
		go func(record data.TemperatureRecord) {
			defer wg.Done()
			country, ok := cities[record.City]
			if !ok {
				return // Skip if country not found
			}

			mu.Lock()
			defer mu.Unlock()

			extremes, ok := countryExtremes[country]
			if !ok {
				extremes = CountryExtremes{Min: record, Max: record}
			}

			if record.Temperature < extremes.Min.Temperature {
				extremes.Min = record
			}
			if record.Temperature > extremes.Max.Temperature {
				extremes.Max = record
			}
			countryExtremes[country] = extremes
		}(record)
	}

	wg.Wait()
	return countryExtremes
}
