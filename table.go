package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"
	"unicode"
)

type processRow struct {
	pid    int
	status processStatus
	cpu    float64
}

func showProcessTable() error {
	clockTicks, err := clockTicksPerSecond()
	if err != nil {
		return err
	}
	entries, err := os.ReadDir("/proc")
	if err != nil {
		return err
	}

	type initialSample struct {
		pid int
		cpu cpuSample
	}
	initial := make([]initialSample, 0, len(entries))
	for _, entry := range entries {
		pid, err := strconv.Atoi(entry.Name())
		if !entry.IsDir() || err != nil || pid <= 0 {
			continue
		}
		before, err := readCPUSample(pid)
		if err == nil {
			initial = append(initial, initialSample{pid: pid, cpu: before})
		}
	}

	// A single wait separates the two passes through the processes.
	time.Sleep(sampleInterval)
	rows := make([]processRow, 0, len(initial))
	for _, first := range initial {
		// Read status between the CPU samples so the start time check also covers this read.
		status, err := readProcessStatus(first.pid)
		if err != nil {
			continue
		}
		after, err := readCPUSample(first.pid)
		if err != nil {
			continue
		}
		cpu, err := cpuPercent(first.cpu, after, clockTicks)
		if err == nil {
			rows = append(rows, processRow{pid: first.pid, status: status, cpu: cpu})
		}
	}

	sort.Slice(rows, func(i, j int) bool {
		if rows[i].cpu == rows[j].cpu {
			return rows[i].pid < rows[j].pid
		}
		return rows[i].cpu > rows[j].cpu
	})
	return writeProcessTable(rows)
}

func writeProcessTable(rows []processRow) error {
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	if _, err := fmt.Fprintln(w, "PID\tNAME\tSTATE\tCPU%\tRSS"); err != nil {
		return err
	}
	for _, row := range rows {
		// Keep control characters in process names from disrupting the table.
		name := strings.Map(func(r rune) rune {
			if unicode.IsControl(r) {
				return '?'
			}
			return r
		}, row.status.name)
		if _, err := fmt.Fprintf(w, "%d\t%s\t%s\t%.1f%%\t%s\n",
			row.pid, name, row.status.state, row.cpu, row.status.rssLabel()); err != nil {
			return err
		}
	}
	return w.Flush()
}
