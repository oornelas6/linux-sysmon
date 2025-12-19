package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type MemStats struct {
	TotalKB     int64   `json:"total_kb"`
	AvailableKB int64   `json:"available_kb"`
	UsedKB      int64   `json:"used_kb"`
	UsedPercent float64 `json:"used_percent"`
}

func readMemStats() (MemStats, error) {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		return MemStats{}, err
	}
	defer file.Close()

	var total, available int64

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "MemTotal:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				total, _ = strconv.ParseInt(fields[1], 10, 64)
			}
		}

		if strings.HasPrefix(line, "MemAvailable:") {
			fields := strings.Fields(line)
			if len(fields) >= 2 {
				available, _ = strconv.ParseInt(fields[1], 10, 64)
			}
		}
	}

	if err := scanner.Err(); err != nil {
		return MemStats{}, err
	}

	used := total - available
	usedPercent := 0.0
	if total > 0 {
		usedPercent = float64(used) / float64(total) * 100
	}

	return MemStats{
		TotalKB:     total,
		AvailableKB: available,
		UsedKB:      used,
		UsedPercent: usedPercent,
	}, nil
}

func main() {
	jsonOut := flag.Bool("json", false, "output as JSON")
	flag.Parse()

	stats, err := readMemStats()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}

	if *jsonOut {
		b, _ := json.MarshalIndent(stats, "", "  ")
		fmt.Println(string(b))
		return
	}

	fmt.Printf("MemTotal: %d kB\n", stats.TotalKB)
	fmt.Printf("MemAvailable: %d kB\n", stats.AvailableKB)
	fmt.Printf("MemUsed: %d kB\n", stats.UsedKB)
	fmt.Printf("MemUsed: %.2f%%\n", stats.UsedPercent)
}
