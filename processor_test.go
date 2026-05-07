package main

import (
	"context"
	"strings"
	"testing"
)

func TestParseLogLine(t *testing.T) {
	line := "2024-01-15 10:30:00,192.168.1.100,GET,/api/users,200,150"
	entry, err := parseLogLine(line)
	if err != nil {
		t.Fatal(err)
	}
	if entry.IP != "192.168.1.100" || entry.StatusCode != 200 {
		t.Fatal("unexpected parsed entry")
	}
}

func TestCalculateStats(t *testing.T) {
	in := make(chan LogEntry, 2)
	in <- LogEntry{IP: "1.1.1.1", StatusCode: 404, ResponseTime: 100}
	in <- LogEntry{IP: "1.1.1.1", StatusCode: 500, ResponseTime: 300}
	close(in)

	stats := calculateStats(in)
	if stats.TotalRequests != 2 || stats.ErrorCount != 2 {
		t.Fatal("bad stats")
	}
	if stats.RequestsByIP["1.1.1.1"] != 2 {
		t.Fatal("bad ip count")
	}
	if stats.AverageRespTime != 200 {
		t.Fatal("bad average")
	}
}

func TestPipelineCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	in := make(chan LogEntry)
	close(in)

	out := processLogs(ctx, in, 3)
	for range out {
	}
}

func TestReadLogsInvalidFile(t *testing.T) {
	_, err := readLogs(context.Background(), "no_such_file.csv")
	if err == nil {
		t.Fatal("expected error")
	}
}

func TestParseInvalidLine(t *testing.T) {
	_, err := parseLogLine(strings.Repeat("a,", 3))
	if err == nil {
		t.Fatal("expected error")
	}
}
