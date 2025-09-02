package main

import (
	"bufio"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"sort"
)

func main() {
	logPath := flag.String("logfile", "", "path to log file ")
	flag.Parse()
	
	if *logPath == "" {
		slog.Info("--path is required")
		os.Exit(1)
	}

	counts := make(map[string]int)

	file, err := os.Open(*logPath)
	if err != nil {
		slog.Error("Error opening file", "file", *logPath, "error", err)
		os.Exit(1)
	}
	defer file.Close()

	// Regex captures the minute: [YYYY-MM-DD HH:MM:SS] NOK -> group(1) is YYYY-MM-DD HH:MM
	re := regexp.MustCompile(`\[(\d{4}-\d{2}-\d{2} \d{2}:\d{2}):\d{2}\] NOK`)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		match := re.FindStringSubmatch(line)
		if len(match) > 1 {
			minuteKey := match[1]
			counts[minuteKey]++
		}
	}
	if err := scanner.Err(); err != nil {
		slog.Error("Error scanning file", "file", *logPath, "error", err)
		os.Exit(1)
	}

	if len(counts) == 0 {
		fmt.Println("No NOK events found")
		return
	}

	// Sort keys chronologically; lexicographic sort works for this timestamp format
	keys := make([]string, 0, len(counts))
	for k := range counts {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	for _, k := range keys {
		fmt.Printf("%s - %d\n", k, counts[k])
	}
}
