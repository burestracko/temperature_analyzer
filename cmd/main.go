package main

import (
	"fmt"
	"log/slog"
	"sync"
	"temperature_analysis/internal/analysis"
	"temperature_analysis/internal/data"
)

const (
	temperatureDataPath = "../data.csv"        // Update this!
	cityDataPath        = "../worldcities.csv" // Update this!
)

func main() {
	// 1. Load Data
	temperatures, err := data.LoadTemperatures(temperatureDataPath)
	if err != nil {
		slog.Error("Error loading temperature data: %v", err)
	}

	cities, err := data.LoadCityData(cityDataPath)
	if err != nil {
		slog.Error("Error loading city data: %v", err)
	}

	// 2. Run Analyses (Concurrent)
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		minTemp, maxTemp := analysis.FindGlobalExtremes(temperatures)
		fmt.Println("Global Minimum Temperature:", minTemp)
		fmt.Println("Global Maximum Temperature:", maxTemp)
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		cityAverages := analysis.CalculateCityAverages(temperatures)
		fmt.Println("\nCity Averages:")
		for city, avg := range cityAverages {
			fmt.Printf("%s: %.2f\n", city, avg)
		}
	}()

	wg.Add(1)
	go func() {
		defer wg.Done()
		countryExtremes := analysis.FindCountryExtremes(temperatures, cities)
		fmt.Println("\nCountry Extremes:")
		for country, extremes := range countryExtremes {
			fmt.Printf("%s: Min=%v, Max=%v\n", country, extremes.Min, extremes.Max)
		}
	}()

	wg.Wait() // Wait for all goroutines to complete
}
