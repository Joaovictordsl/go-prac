package main

import (
	"fmt"
	"strconv"
	"strings"
)

func LogAnalyzer(str string) string {
	count := map[string]int{}
	logs := strings.Split(str, ";")
	for _, log := range logs {
		parts := strings.Fields(log)
		ip := parts[0]
		status, _ := strconv.Atoi(parts[1])
		if status >= 500 && status <= 599 {
			count[ip]++
		}
	}

	if len(count) == 0 {
		return "none"
	}

	best := ""
	biggest := 0

	for ip, total := range count {
		if total > biggest || (total == biggest && ip < best) {
			biggest = total
			best = ip
		}
	}

	return best
}

func main() {

	log := "10.0.0.1 500;10.0.0.2 200;10.0.0.1 502;10.0.0.3 503"

	fmt.Println(LogAnalyzer(log))

}
