package main

import (
	"os"
	"strconv"

	"github.com/krzysztof-turowski/distributed-framework/leader/clique/sync_kutten_robinson_tan_zhu"
	"github.com/krzysztof-turowski/distributed-framework/lib"
)

// Usage: go run example/leader_clique_sync_kutten_robinson_tan_zhu.go <n> <k>
// Runs the algorithm on a clique of n nodes in 2k-3 rounds (k >= 3).
func main() {
	n, _ := strconv.Atoi(os.Args[1])
	k, _ := strconv.Atoi(os.Args[2])
	vertices, synchronizer := lib.BuildSynchronizedCompleteGraph(n)
	sync_kutten_robinson_tan_zhu.Run(vertices, synchronizer, k)
}
