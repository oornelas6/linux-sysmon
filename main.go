package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("/proc/meminfo")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var memTotal, memAvailable int64

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()

		if strings.HasPrefix(line, "MemTotal") {
			fields := strings.Fields(line)
			memTotal, _ = strconv.ParseInt(fields[1], 10, 64)
		}

		if strings.HasPrefix(line, "MemAvailable") {
			fields := strings.Fields(line)
			memAvailable, _ = strconv.ParseInt(fields[1], 10, 64)
		}
	}

	if err := scanner.Err(); err != nil {
		panic(err)
	}

	used := memTotal - memAvailable
	usedPercent := float64(used) / float64(memTotal) * 100

	fmt.Printf("Memory Used: %.2f%%\n", usedPercent)
}
