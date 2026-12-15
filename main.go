package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type processStatus struct {
	pid    string
	name   string
	state  string
	rssKiB *uint64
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
	status, err := parseStatus(string(data))
	if err != nil {
		return fmt.Errorf("%s: %w", statusPath, err)
	}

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
		status.pid, status.name, status.state, status.rssLabel(), cpu)
	return nil
}

func parseStatus(data string) (processStatus, error) {
	var status processStatus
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
			fields := strings.Fields(value)
			if len(fields) != 2 || fields[1] != "kB" {
				return processStatus{}, fmt.Errorf("invalid VmRSS field %q", value)
			}
			kib, err := strconv.ParseUint(fields[0], 10, 64)
			if err != nil {
				return processStatus{}, fmt.Errorf("invalid VmRSS value: %w", err)
			}
			// Linux uses the label kB for units of 1024 bytes here.
			status.rssKiB = &kib
		}
	}
	return status, nil
}

func (status processStatus) rssLabel() string {
	if status.rssKiB == nil {
		return "unavailable"
	}
	return fmt.Sprintf("%.2f MiB", float64(*status.rssKiB)/1024)
}
