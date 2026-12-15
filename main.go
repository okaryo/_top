package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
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

	if err := showProcess(pid); err != nil {
		fmt.Fprintf(os.Stderr, "_top: %v\n", err)
		os.Exit(1)
	}
}

func showProcess(pid int) error {
	clockTicks, err := clockTicksPerSecond()
	if err != nil {
		return err
	}

	statPath := fmt.Sprintf("/proc/%d/stat", pid)
	before, err := readCPUSample(statPath)
	if err != nil {
		return err
	}

	statusPath := fmt.Sprintf("/proc/%d/status", pid)
	data, err := os.ReadFile(statusPath)
	if err != nil {
		return err
	}
	status := parseStatus(string(data))

	time.Sleep(time.Second)
	after, err := readCPUSample(statPath)
	if err != nil {
		return err
	}
	cpu, err := cpuPercent(before, after, clockTicks)
	if err != nil {
		return fmt.Errorf("PID %d: %w", pid, err)
	}

	fmt.Printf("PID: %s\nName: %s\nState: %s\nRSS: %s\nCPU: %.1f%%\n",
		status.pid, status.name, status.state, status.rss, cpu)
	return nil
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
