package data

import (
	"encoding/csv"
	"fmt"
	"os"
)

type City struct {
	Name    string
	Country string
}

func LoadCityData(filePath string) (map[string]string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("error opening file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.FieldsPerRecord = -1 // Allows variable number of fields

	// Skip header row (if present)
	_, err = reader.Read()
	if err != nil {
		return nil, fmt.Errorf("error reading header row: %w", err)
	}

	cityMap := make(map[string]string)
	for {
		record, err := reader.Read()
		if err != nil {
			break // Assume io.EOF is the only error here
		}

		if len(record) < 7 { // Check if enough fields exist
			continue // Skip incomplete records
		}

		cityName := record[1]    // City name
		countryName := record[4] // Country name
		cityMap[cityName] = countryName
	}

	return cityMap, nil
}
