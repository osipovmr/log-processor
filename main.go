package main

import (
	"context"
	"fmt"
	"log"
	"sync"
)

type LogEntry struct {
	Timestamp    string // время в формате "2024-01-15 10:30:00"
	IP           string // IP адрес клиента
	Method       string // HTTP метод (GET, POST и т.д.)
	URL          string // путь запроса
	StatusCode   int    // HTTP статус код
	ResponseTime int    // время ответа в миллисекундах
}

type Statistics struct {
	TotalRequests   int            // общее количество запросов
	ErrorCount      int            // количество ошибок (статус >= 400)
	RequestsByIP    map[string]int // количество запросов с каждого IP
	AverageRespTime float64        // среднее время ответа
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	filePath := "./testdata/logs.csv"
	const workers = 1
	logs, err := readLogs(ctx, filePath)
	if err != nil {
		log.Fatal(err)
	}
	processed := processLogs(ctx, logs, workers)
	filtered := filterLogs(processed, 0)

	stats := calculateStats(filtered)

	fmt.Printf("Total requests: %d\n", stats.TotalRequests)
	fmt.Printf("Error requests: %d\n", stats.ErrorCount)
	fmt.Printf("Average response time: %.2f ms\n", stats.AverageRespTime)
	fmt.Println("Top IPs:")
	printTopIPs(stats.RequestsByIP, 3)
}

// Обработка логов с использованием worker pool
func processLogs(ctx context.Context, input <-chan LogEntry, numWorkers int) <-chan LogEntry {
	out := make(chan LogEntry)
	if numWorkers < 3 {
		numWorkers = 3
	}

	var wg sync.WaitGroup
	wg.Add(numWorkers)

	worker := func() {
		defer wg.Done()
		for {
			select {
			case <-ctx.Done():
				return
			case entry, ok := <-input:
				if !ok {
					return
				}
				select {
				case <-ctx.Done():
					return
				case out <- entry:
				}
			}
		}
	}

	for i := 0; i < numWorkers; i++ {
		go worker()
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}
