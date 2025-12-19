package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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
		TotalKB: total, AvailableKB: available,
		UsedKB:      used,
		UsedPercent: usedPercent,
	}, nil
}

func main() {
	jsonOut := flag.Bool("json", false, "output as JSON")
	interval := flag.Int("interval", 0, "repeat every N seconds (0 = run once)")
	cpuWarn := flag.Float64("cpu-warn", 0, "warn if CPU usage >= N percent (0 = disabled)")
	memWarn := flag.Float64("mem-warn", 0, "warn if memory usage >= N percent (0 = disabled)")
	flag.Parse()

	type Output struct {
		MemStats
		CPUPercent float64  `json:"cpu_percent"`
		Status     string   `json:"status"`
		Violations []string `json:"violations,omitempty"`
	}

	runOnce := func() int {
		stats, err := readMemStats()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}

		cpuUsage, err := readCPUUsage()
		if err != nil {
			fmt.Fprintln(os.Stderr, "error:", err)
			return 1
		}

		status := "OK"
		var violations []string

		if *cpuWarn > 0 && cpuUsage >= *cpuWarn {
			status = "WARN"
			violations = append(violations, fmt.Sprintf("cpu_percent>=%.2f (got %.2f)", *cpuWarn, cpuUsage))
		}
		if *memWarn > 0 && stats.UsedPercent >= *memWarn {
			status = "WARN"
			violations = append(violations, fmt.Sprintf("mem_used_percent>=%.2f (got %.2f)", *memWarn, stats.UsedPercent))
		}

		if *jsonOut {
			out := Output{
				MemStats:   stats,
				CPUPercent: cpuUsage,
				Status:     status,
				Violations: violations,
			}
			b, _ := json.MarshalIndent(out, "", "  ")
			fmt.Println(string(b))
		} else {
			fmt.Printf("MemTotal: %d kB\n", stats.TotalKB)
			fmt.Printf("MemAvailable: %d kB\n", stats.AvailableKB)
			fmt.Printf("MemUsed: %d kB\n", stats.UsedKB)
			fmt.Printf("MemUsed: %.2f%%\n", stats.UsedPercent)
			fmt.Printf("CPU Usage: %.2f%%\n", cpuUsage)

			if status == "WARN" {
				fmt.Fprintln(os.Stderr, "WARN:", strings.Join(violations, "; "))
			}
		}

		if status == "WARN" {
			return 2
		}
		return 0
	}

	if *interval <= 0 {
		os.Exit(runOnce())
	}

	for {
		code := runOnce()
		if code != 0 {
			os.Exit(code) // automation-friendly: fail fast on first breach
		}
		time.Sleep(time.Duration(*interval) * time.Second)
	}
}

func readCPUUsage() (float64, error) {
	readStat := func() (idle, total int64, err error) {
		file, err := os.Open("/proc/stat")
		if err != nil {
			return
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		if scanner.Scan() {
			fields := strings.Fields(scanner.Text())
			for i := 1; i < len(fields); i++ {
				val, _ := strconv.ParseInt(fields[i], 10, 64)
				total += val
				if i == 4 || i == 5 { // idle + iowait
					idle += val
				}
			}
		}
		return
	}

	idle1, total1, _ := readStat()
	time.Sleep(1000 * time.Millisecond)
	idle2, total2, _ := readStat()

	idleDelta := idle2 - idle1
	totalDelta := total2 - total1

	if totalDelta == 0 {
		return 0, nil
	}

	usage := 100 * (1 - float64(idleDelta)/float64(totalDelta))
	return usage, nil
}
