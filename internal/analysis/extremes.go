package analysis

import (
	"sync"
	"temperature_analysis/internal/data"
)

func FindGlobalExtremes(temperatures []data.TemperatureRecord) (min data.TemperatureRecord, max data.TemperatureRecord) {
	if len(temperatures) == 0 {
		return // Handle empty slice appropriately
	}

	min = temperatures[0]
	max = temperatures[0]

	var wg sync.WaitGroup
	recordChan := make(chan data.TemperatureRecord, 100) // Buffered channel

	numWorkers := 4 // Adjust number of workers as needed
	wg.Add(numWorkers)

	// Worker goroutines
	for i := 0; i < numWorkers; i++ {
		go func() {
			defer wg.Done()
			for record := range recordChan {
				if record.Temperature < min.Temperature {
					min = record
				}
				if record.Temperature > max.Temperature {
					max = record
				}
			}
		}()
	}

	// Feed records into the channel
	for _, record := range temperatures {
		recordChan <- record
	}
	close(recordChan) // Signal workers that no more data is coming

	wg.Wait() // Wait for all workers to complete
	return min, max
}
