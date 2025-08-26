package data

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

type TemperatureRecord struct {
	Time        time.Time
	City        string
	Temperature float64
}

func LoadTemperatures(dirPath string) ([]TemperatureRecord, error) {
	var temperatures []TemperatureRecord
	var mu sync.Mutex // Protect concurrent access to temperatures slice

	err := filepath.Walk(dirPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil // Skip directories
		}
		if strings.HasSuffix(path, ".csv") { // Assuming .csv files
			fileTemperatures, err := readTemperatureFile(path)
			if err != nil {
				return fmt.Errorf("error reading file %s: %w", path, err)
			}

			mu.Lock()
			temperatures = append(temperatures, fileTemperatures...)
			mu.Unlock()
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	return temperatures, nil
}

func readTemperatureFile(filePath string) ([]TemperatureRecord, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var temperatures []TemperatureRecord
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ",") // Assuming CSV format
		if len(parts) != 3 {
			continue // Skip malformed lines
		}

		timeValue, err := time.Parse(time.RFC3339, parts[0])
		if err != nil {
			continue // Skip lines with invalid timestamps
		}

		temperatureValue, err := strconv.ParseFloat(parts[2], 64)
		if err != nil {
			continue // Skip lines with invalid temperature
		}

		record := TemperatureRecord{
			Time:        timeValue,
			City:        parts[1],
			Temperature: temperatureValue,
		}
		temperatures = append(temperatures, record)
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return temperatures, nil
}
