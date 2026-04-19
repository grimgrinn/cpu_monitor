package main

import (
	"fmt"
	"os"
	"time"
)

func main() {
	for {
		file, err := os.ReadFile("/proc/loadavg")
		if err != nil {
		fmt.Fprintf(os.Stderr, "error open file %v\n", err)
		os.Exit(1)
	}
		fmt.Printf("%v", string(file))
		time.Sleep(10 * time.MilliSecond)
		fmt.Print("\033[1A\033[K")
	}
}
