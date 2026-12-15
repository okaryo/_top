package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const sampleInterval = time.Second

type cpuSample struct {
	sampledAt  time.Time
	cpuTicks   uint64
	startTicks uint64
}

func readCPUSample(pid int) (cpuSample, error) {
	path := fmt.Sprintf("/proc/%d/stat", pid)
	data, err := os.ReadFile(path)
	if err != nil {
		return cpuSample{}, err
	}
	sampledAt := time.Now()

	// The name is enclosed in parentheses and can itself contain spaces or parentheses.
	stat := string(data)
	nameEnd := strings.LastIndexByte(stat, ')')
	if nameEnd == -1 {
		return cpuSample{}, fmt.Errorf("%s: missing process name delimiter", path)
	}
	fields := strings.Fields(stat[nameEnd+1:])

	// The remaining fields start at field 3 (state) in proc_pid_stat(5).
	const (
		utimeIndex     = 14 - 3
		stimeIndex     = 15 - 3
		startTimeIndex = 22 - 3
	)
	if len(fields) <= startTimeIndex {
		return cpuSample{}, fmt.Errorf("%s: incomplete process stat", path)
	}
	userTicks, userErr := strconv.ParseUint(fields[utimeIndex], 10, 64)
	systemTicks, systemErr := strconv.ParseUint(fields[stimeIndex], 10, 64)
	startTicks, startErr := strconv.ParseUint(fields[startTimeIndex], 10, 64)
	if userErr != nil || systemErr != nil || startErr != nil {
		return cpuSample{}, fmt.Errorf("%s: invalid CPU counters or process start time", path)
	}
	return cpuSample{sampledAt: sampledAt, cpuTicks: userTicks + systemTicks, startTicks: startTicks}, nil
}

func cpuPercent(before, after cpuSample, clockTicks uint64) (float64, error) {
	if before.startTicks != after.startTicks {
		return 0, errors.New("process changed during sampling")
	}
	if after.cpuTicks < before.cpuTicks {
		return 0, errors.New("CPU time decreased during sampling")
	}

	cpuSeconds := float64(after.cpuTicks-before.cpuTicks) / float64(clockTicks)
	elapsedSeconds := after.sampledAt.Sub(before.sampledAt).Seconds()
	return cpuSeconds / elapsedSeconds * 100, nil
}

func clockTicksPerSecond() (uint64, error) {
	const atClockTicks = 17 // AT_CLKTCK in Linux's auxiliary vector
	const wordBytes = strconv.IntSize / 8
	const entryBytes = 2 * wordBytes

	data, err := os.ReadFile("/proc/self/auxv")
	if err != nil {
		return 0, err
	}
	for len(data) >= entryBytes {
		tag := auxvWord(data[:wordBytes])
		if tag == 0 {
			break
		}
		if tag == atClockTicks {
			if ticks := auxvWord(data[wordBytes:entryBytes]); ticks > 0 {
				return ticks, nil
			}
			break
		}
		data = data[entryBytes:]
	}
	return 0, errors.New("/proc/self/auxv: missing or invalid AT_CLKTCK")
}

func auxvWord(data []byte) uint64 {
	if strconv.IntSize == 32 {
		return uint64(binary.NativeEndian.Uint32(data))
	}
	return binary.NativeEndian.Uint64(data)
}
