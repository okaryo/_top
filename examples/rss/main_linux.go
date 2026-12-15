package main

import (
	"fmt"
	"log"
	"os"
	"strings"
	"syscall"
)

func main() {
	if err := observeRSS(); err != nil {
		log.Fatal(err)
	}
}

func observeRSS() error {
	const regionSize = 32 << 20
	pageSize := os.Getpagesize()
	fmt.Printf("Mapping %d MiB, page size %d bytes\n", regionSize>>20, pageSize)

	if err := printStatus("Before mmap"); err != nil {
		return err
	}
	region, err := syscall.Mmap(-1, 0, regionSize, syscall.PROT_READ|syscall.PROT_WRITE,
		syscall.MAP_PRIVATE|syscall.MAP_ANON)
	if err != nil {
		return fmt.Errorf("mmap: %w", err)
	}
	defer syscall.Munmap(region)

	if err := printStatus("After mmap"); err != nil {
		return err
	}
	for offset := 0; offset < len(region); offset += pageSize {
		region[offset] = 1
	}
	return printStatus("After writing one byte per page")
}

func printStatus(label string) error {
	data, err := os.ReadFile("/proc/self/status")
	if err != nil {
		return err
	}

	fmt.Println(label)
	for _, line := range strings.Split(string(data), "\n") {
		field, _, _ := strings.Cut(line, ":")
		switch field {
		case "VmSize", "VmRSS", "RssAnon":
			fmt.Println(line)
		}
	}
	return nil
}
