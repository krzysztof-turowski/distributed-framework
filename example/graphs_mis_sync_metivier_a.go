package main

import (
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/krzysztof-turowski/distributed-framework/graphs/mis/sync_metivier_a"
)

const exitFailure = 1

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "Usage: <n> <p> [delay_ms]")
		os.Exit(exitFailure)
	}

	n, err := strconv.Atoi(os.Args[1])
	if err != nil || n < 1 {
		fmt.Fprintln(os.Stderr, "Invalid size specification")
		os.Exit(exitFailure)
	}
	p, err := strconv.ParseFloat(os.Args[2], 64)
	if err != nil || p < 0 || p > 1 {
		fmt.Fprintln(os.Stderr, "Invalid p specification")
		os.Exit(exitFailure)
	}
	if len(os.Args) > 3 {
		delay, err := strconv.Atoi(os.Args[3])
		if err != nil || delay < 0 {
			fmt.Fprintln(os.Stderr, "Invalid delay specification")
			os.Exit(exitFailure)
		}
		sync_metivier_a.Delay = time.Duration(delay) * time.Millisecond
	}

	sync_metivier_a.Run(n, p)
}
