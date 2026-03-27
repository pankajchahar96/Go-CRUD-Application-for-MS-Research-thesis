package main

import (
	"encoding/csv"
	"os"
	"strconv"
	"sync"
	"time"
)

var mu sync.Mutex

func logCSV(operation string, duration int64) {
	mu.Lock()
	defer mu.Unlock()

	file, _ := os.OpenFile("go_mysql_results.csv",
		os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	writer.Write([]string{
		time.Now().Format(time.RFC3339),
		operation,
		strconv.FormatInt(duration, 10),
	})
}
