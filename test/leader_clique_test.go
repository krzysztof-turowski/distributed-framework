package test

import (
	"fmt"
	"io/ioutil"
	"log"
	"math"
	"math/rand"
	"testing"

	"github.com/krzysztof-turowski/distributed-framework/leader/clique/async_afek_gafni_b"
	"github.com/krzysztof-turowski/distributed-framework/leader/clique/async_humblet"
	"github.com/krzysztof-turowski/distributed-framework/leader/clique/async_korach_moran_zaks"
	"github.com/krzysztof-turowski/distributed-framework/leader/clique/async_loui_matsushita_west"
	"github.com/krzysztof-turowski/distributed-framework/leader/clique/sync_kutten_robinson_tan_zhu"
	"github.com/krzysztof-turowski/distributed-framework/lib"
)

// kuttenRobinsonTanZhuMessageBound is the worst-case number of messages from
// the analysis in Section 3.3: before iteration i at most n / d_{i-1}
// survivors remain, each sends d_i CANDIDATEs and receives at most d_i ACKs,
// and before the final round at most n / d_{k-2} survivors broadcast.
func kuttenRobinsonTanZhuMessageBound(n, k int) int {
	refs := func(i int) int {
		d := int(math.Ceil(math.Pow(float64(n), float64(i)/float64(k-1)) - 1e-9))
		if d > n-1 {
			d = n - 1
		}
		return d
	}
	bound, survivors := 0, n
	for i := 1; i <= k-2; i++ {
		bound += 2 * survivors * refs(i)
		if d := refs(i); d > 0 && n/d < survivors {
			survivors = n / d
		}
	}
	return bound + survivors*(n-1)
}

func TestKuttenRobinsonTanZhu(t *testing.T) {
	checkLogOutput()
	for k := 3; k <= 6; k++ {
		for n := 1; n <= 60; n++ {
			nodes, synchronizer := lib.BuildSynchronizedCompleteGraph(n)
			messages, rounds := sync_kutten_robinson_tan_zhu.Run(nodes, synchronizer, k)
			if rounds != 2*k-3 {
				t.Errorf("n=%d k=%d: expected %d rounds, got %d", n, k, 2*k-3, rounds)
			}
			if bound := kuttenRobinsonTanZhuMessageBound(n, k); messages > bound {
				t.Errorf("n=%d k=%d: %d messages exceed bound %d", n, k, messages, bound)
			}
		}
	}
}

// BenchmarkKuttenRobinsonTanZhu runs the algorithm for a grid of n and k and,
// besides time, reports the average number of messages and rounds, together
// with the ratio messages / (k n^(1+1/(k-1))) predicted by Theorem 3.10.
// Run a subset with e.g.: go test ./test -run XXX -bench 'KuttenRobinsonTanZhu/n=256'
func BenchmarkKuttenRobinsonTanZhu(b *testing.B) {
	log.SetOutput(ioutil.Discard)

	for _, n := range []int{16, 64, 256, 1024} {
		for _, k := range []int{3, 5, 7, 10} {
			n, k := n, k
			b.Run(fmt.Sprintf("n=%d/k=%d", n, k), func(b *testing.B) {
				rand.Seed(0)
				totalMessages, totalRounds := 0, 0
				for i := 0; i < b.N; i++ {
					nodes, synchronizer := lib.BuildSynchronizedCompleteGraph(n)
					messages, rounds := sync_kutten_robinson_tan_zhu.Run(nodes, synchronizer, k)
					totalMessages += messages
					totalRounds += rounds
				}
				avgMessages := float64(totalMessages) / float64(b.N)
				predicted := float64(k) * math.Pow(float64(n), 1+1/float64(k-1))
				b.ReportMetric(avgMessages, "msgs")
				b.ReportMetric(float64(totalRounds)/float64(b.N), "rounds")
				b.ReportMetric(avgMessages/predicted, "ratio")
			})
		}
	}
}

func TestHumblet(t *testing.T) {
	checkLogOutput()

	for n := 2; n <= 100; n++ {
		nodes, runner := lib.BuildCompleteGraph(n)
		async_humblet.Run(nodes, runner)
	}
}

func TestLouiMatsushitaWest(t *testing.T) {
	checkLogOutput()

	for n := 2; n <= 100; n++ {
		nodes, runner := lib.BuildHamiltonianOrientedCompleteGraph(n)
		async_loui_matsushita_west.Run(nodes, runner)
	}
}

func TestKorachMoranZaks(t *testing.T) {
	checkLogOutput()
	for n := 2; n <= 100; n++ {
		nodes, runner := lib.BuildCompleteGraph(n)
		async_korach_moran_zaks.Run(nodes, runner)
	}
}

func TestAfekGafniB(t *testing.T) {
	checkLogOutput()
	for n := 2; n <= 100; n++ {
		nodes, runner := lib.BuildCompleteGraph(n)
		async_afek_gafni_b.Run(nodes, runner)
	}
}

func BenchmarkHumblet(b *testing.B) {
	log.SetOutput(ioutil.Discard)

	for i := 0; i < b.N; i++ {
		rand.Seed(0)
		nodes, runner := lib.BuildCompleteGraph(100)
		async_humblet.Run(nodes, runner)
	}
}

func BenchmarkLouiMatsushitaWest(b *testing.B) {
	log.SetOutput(ioutil.Discard)

	for i := 0; i < b.N; i++ {
		rand.Seed(0)
		nodes, runner := lib.BuildHamiltonianOrientedCompleteGraph(100)
		async_loui_matsushita_west.Run(nodes, runner)
	}
}

func BenchmarkKorachMoranZaks(b *testing.B) {
	log.SetOutput(ioutil.Discard)

	for i := 0; i < b.N; i++ {
		rand.Seed(0)
		nodes, runner := lib.BuildCompleteGraph(100)
		async_korach_moran_zaks.Run(nodes, runner)
	}
}

func BenchmarkAfekGafniB(b *testing.B) {
	log.SetOutput(ioutil.Discard)

	for i := 0; i < b.N; i++ {
		rand.Seed(0)
		nodes, runner := lib.BuildCompleteGraph(100)
		async_afek_gafni_b.Run(nodes, runner)
	}
}
