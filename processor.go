package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// Чтение логов из файла
func readLogs(ctx context.Context, filename string) (<-chan LogEntry, error) {
	ch := make(chan LogEntry)
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(file)
	fileData, _ := os.ReadFile(file.Name())
	first := true
	go func() {
		defer close(ch)
		for _, line := range strings.Split(string(fileData), "\n") {
			if first {
				first = false
				continue
			}
			logEntry, entryError := parseLogLine(line)
			if entryError != nil {
				log.Println(entryError)
			}
			ch <- logEntry
		}

	}()
	return ch, nil
}

// Фильтрация записей по статусу-коду
func filterLogs(input <-chan LogEntry, minStatus int) <-chan LogEntry {
	out := make(chan LogEntry)
	go func() {
		defer close(out)
		for entry := range input {
			if entry.StatusCode >= minStatus {
				out <- entry
			}
		}
	}()
	return out
}

// Подсчет статистики
func calculateStats(input <-chan LogEntry) Statistics {
	stats := Statistics{
		RequestsByIP: make(map[string]int),
	}
	var totalRespTime int

	for entry := range input {
		stats.TotalRequests++
		if entry.StatusCode >= 400 {
			stats.ErrorCount++
		}
		stats.RequestsByIP[entry.IP]++
		totalRespTime += entry.ResponseTime
	}

	if stats.TotalRequests > 0 {
		stats.AverageRespTime = float64(totalRespTime) / float64(stats.TotalRequests)
	}

	return stats
}

// Парсинг строки CSV в структуру LogEntry
func parseLogLine(line string) (LogEntry, error) {
	parts := strings.Split(line, ",")
	if len(parts) != 6 {
		return LogEntry{}, fmt.Errorf("invalid log line: %q", line)
	}

	status, err := strconv.Atoi(strings.TrimSpace(parts[4]))
	if err != nil {
		return LogEntry{}, fmt.Errorf("invalid status code: %w", err)
	}

	respTime, err := strconv.Atoi(strings.TrimSpace(parts[5]))
	if err != nil {
		return LogEntry{}, fmt.Errorf("invalid response time: %w", err)
	}

	return LogEntry{
		Timestamp:    strings.TrimSpace(parts[0]),
		IP:           strings.TrimSpace(parts[1]),
		Method:       strings.TrimSpace(parts[2]),
		URL:          strings.TrimSpace(parts[3]),
		StatusCode:   status,
		ResponseTime: respTime,
	}, nil
}

// Вывод топ IP адресов (дополнительно)
func printTopIPs(requestsByIP map[string]int, n int) {
	type pair struct {
		ip    string
		count int
	}

	items := make([]pair, 0, len(requestsByIP))
	for ip, count := range requestsByIP {
		items = append(items, pair{ip: ip, count: count})
	}

	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if items[j].count > items[i].count {
				items[i], items[j] = items[j], items[i]
			}
		}
	}

	if n > len(items) {
		n = len(items)
	}

	for i := 0; i < n; i++ {
		fmt.Printf("%s: %d\n", items[i].ip, items[i].count)
	}
}
