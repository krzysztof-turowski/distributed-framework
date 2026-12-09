// Randomized distributed MIS algorithm (Algorithm A) from:
// Y. Métivier, J.M. Robson, N. Saheb-Djahromi, A. Zemmari,
// "An Optimal Bit Complexity Randomized Distributed MIS Algorithm", SIROCCO 2009.
package sync_metivier_a

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/krzysztof-turowski/distributed-framework/lib"
)

// Delay is the pause between synchronous rounds in Synchronize.
var Delay time.Duration

type status int

const (
	undecided status = -1
	notInMIS  status = 0
	inMIS     status = 1
)

type stage byte

const (
	receiveValuesStage stage = iota
	receiveInMISStage
	receiveNotInMISStage
)

type state struct {
	Status   status
	Stage    stage
	Value    float64
	Active   []bool // neighbors still in the graph during the current phase
	ToRemove []bool // In-MIS-set + Not-In-MIS-set, erased at the end of the phase
}

func makeState(degree int) state {
	active := make([]bool, degree)
	for i := range active {
		active[i] = true
	}
	return state{
		Status:   undecided,
		Active:   active,
		ToRemove: make([]bool, degree),
	}
}

// Phase start: draw x(u) from [0, 1] and send it to all active neighbors.
func (s *state) startPhase(v lib.Node) {
	s.Value = rand.Float64()
	payload := encodeFloat64(s.Value)
	for i, alive := range s.Active {
		if alive {
			log.Printf("Node %d sends value %.6f to node %d", v.GetIndex(), s.Value, v.GetOutNeighbors()[i].GetIndex())
			v.SendMessage(i, payload)
		}
	}
	s.Stage = receiveValuesStage
}

// Round 1/3 of a phase: receive x(w), check local minimum, and send In-MIS.
func (s *state) handleValues(v lib.Node) {
	isLocalMin := true
	for i, alive := range s.Active {
		if !alive {
			continue
		}
		neighborVal := decodeFloat64(v.ReceiveMessage(i))
		if neighborVal == s.Value {
			panic(fmt.Sprintf("node %d and neighbor %d drew identical value %.17g",
				v.GetIndex(), v.GetOutNeighbors()[i].GetIndex(), s.Value))
		}
		if neighborVal < s.Value {
			isLocalMin = false
		}
	}
	if isLocalMin {
		s.Status = inMIS
		log.Printf("Node %d joins MIS (value %.6f)", v.GetIndex(), s.Value)
	}
	s.broadcastFlag(v, s.Status == inMIS, "In-MIS")
	s.Stage = receiveInMISStage
}

// Round 2/3 of a phase: receive In-MIS, set notInMIS if needed, and send Not-In-MIS.
func (s *state) handleInMIS(v lib.Node) {
	for i, alive := range s.Active {
		if !alive {
			continue
		}
		if v.ReceiveMessage(i) != nil {
			s.ToRemove[i] = true
			s.Status = notInMIS
		}
	}
	s.broadcastFlag(v, s.Status == notInMIS, "Not-In-MIS")
	s.Stage = receiveNotInMISStage
}

// Round 3/3 of a phase: receive Not-In-MIS, erase removed neighbors, halt or start next phase.
func (s *state) handleNotInMIS(v lib.Node) bool {
	for i, alive := range s.Active {
		if !alive {
			continue
		}
		if v.ReceiveMessage(i) != nil {
			s.ToRemove[i] = true
		}
	}
	for i, remove := range s.ToRemove {
		if remove {
			s.Active[i] = false
		}
	}
	if s.Status != undecided {
		return true
	}
	s.startPhase(v)
	return false
}

// broadcastFlag sends a 1-byte signal when sendFlag is true, or nil otherwise.
// Sending nil keeps synchronous channels aligned without counting as a message in lib.
func (s *state) broadcastFlag(v lib.Node, sendFlag bool, label string) {
	var payload []byte
	if sendFlag {
		payload = []byte{1}
	}
	for i, alive := range s.Active {
		if !alive {
			continue
		}
		if payload != nil {
			log.Printf("Node %d sends %s to node %d", v.GetIndex(), label, v.GetOutNeighbors()[i].GetIndex())
		}
		v.SendMessage(i, payload)
	}
}

func initialize(v lib.Node) bool {
	s := makeState(v.GetOutChannelsCount())
	s.startPhase(v)
	setState(v, s)
	return false
}

// process executes one synchronous round:
// load state, receive messages from the previous round, compute, send messages, save state.
func process(v lib.Node) bool {
	s := getState(v)
	done := false

	switch s.Stage {
	case receiveValuesStage:
		s.handleValues(v)
	case receiveInMISStage:
		s.handleInMIS(v)
	case receiveNotInMISStage:
		done = s.handleNotInMIS(v)
	}

	setState(v, s)
	return done
}

// Each StartProcessing/FinishProcessing pair synchronizes one round with Synchronizer.
func run(v lib.Node) {
	v.StartProcessing()
	finish := initialize(v)
	v.FinishProcessing(finish)

	for !finish {
		v.StartProcessing()
		finish = process(v)
		v.FinishProcessing(finish)
	}
}

func encodeFloat64(val float64) []byte {
	buf := make([]byte, 8)
	binary.LittleEndian.PutUint64(buf, math.Float64bits(val))
	return buf
}

func decodeFloat64(buf []byte) float64 {
	return math.Float64frombits(binary.LittleEndian.Uint64(buf))
}

func getState(v lib.Node) state {
	var s state
	json.Unmarshal(v.GetState(), &s)
	return s
}

func setState(v lib.Node, s state) {
	data, _ := json.Marshal(s)
	v.SetState(data)
}

// check verifies that the selected vertices form a valid maximal independent set.
func check(nodes []lib.Node) {
	var misNodes []int
	for _, node := range nodes {
		st := getState(node).Status
		if st == undecided {
			panic(fmt.Sprintf("node %d finished undecided", node.GetIndex()))
		}
		hasMISNeighbor := false
		for _, neighbor := range node.GetOutNeighbors() {
			if getState(neighbor).Status == inMIS {
				hasMISNeighbor = true
				break
			}
		}
		if st == inMIS {
			if hasMISNeighbor {
				panic(fmt.Sprintf("node %d in MIS is adjacent to another MIS node", node.GetIndex()))
			}
			misNodes = append(misNodes, node.GetIndex())
		} else if !hasMISNeighbor {
			panic(fmt.Sprintf("node %d is not in MIS and has no MIS neighbor", node.GetIndex()))
		}
	}
	log.Printf("Valid MIS computed (size %d/%d): %v", len(misNodes), len(nodes), misNodes)
}

// RunGraph executes Algorithm A on a given synchronized graph.
func RunGraph(nodes []lib.Node, synchronizer lib.Synchronizer) (int, int) {
	for _, node := range nodes {
		go run(node)
	}
	synchronizer.Synchronize(Delay)
	check(nodes)
	return synchronizer.GetStats()
}

// Run executes Algorithm A on a random graph G(n, 1-p).
func Run(n int, p float64) (int, int) {
	nodes, synchronizer := lib.BuildSynchronizedRandomGraph(n, p)
	return RunGraph(nodes, synchronizer)
}
