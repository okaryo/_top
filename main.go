package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

type processStatus struct {
	pid   string
	name  string
	state string
	rss   string
}

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "Usage: _top PID")
		os.Exit(2)
	}

	pid, err := strconv.Atoi(os.Args[1])
	if err != nil || pid <= 0 {
		fmt.Fprintf(os.Stderr, "_top: PID must be a positive integer, got %q\n", os.Args[1])
		os.Exit(2)
	}

	path := fmt.Sprintf("/proc/%d/status", pid)
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "_top: %v\n", err)
		os.Exit(1)
	}

	status := parseStatus(string(data))
	fmt.Printf("PID: %s\nName: %s\nState: %s\nRSS: %s\n",
		status.pid, status.name, status.state, status.rss)
}

func parseStatus(data string) processStatus {
	status := processStatus{rss: "unavailable"}
	for _, line := range strings.Split(data, "\n") {
		field, value, found := strings.Cut(line, ":\t")
		if !found {
			continue
		}
		switch field {
		case "Pid":
			status.pid = value
		case "Name":
			status.name = value
		case "State":
			status.state = value
		case "VmRSS":
			status.rss = strings.TrimSpace(value)
		}
	}
	return status
}
