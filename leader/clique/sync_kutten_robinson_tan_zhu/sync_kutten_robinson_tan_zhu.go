// Package sync_kutten_robinson_tan_zhu implements deterministic leader election
// in a synchronous clique with simultaneous wake-up, in l = 2k-3 rounds.
// Kutten, Robinson, Tan, Zhu, "Improved Tradeoffs for Leader Election", Sec. 3.3.
package sync_kutten_robinson_tan_zhu

import (
	"encoding/json"
	"log"
	"math"

	"github.com/krzysztof-turowski/distributed-framework/lib"
)

type statusType int

const (
	survivor statusType = iota
	eliminated
	leader
	nonLeader
)

type messageType int

const (
	msgCandidate messageType = iota
	msgAck
	msgAnnounce
)

func (m messageType) String() string {
	return [...]string{"CANDIDATE", "ACK", "ANNOUNCE"}[m]
}

type message struct {
	Type messageType
	ID   int
}

type state struct {
	K        int
	Round    int // last received round
	Status   statusType
	Referees int // referees contacted in the current iteration
	LeaderID int
}

func getState(v lib.Node) *state {
	var st state
	json.Unmarshal(v.GetState(), &st)
	return &st
}

func setState(v lib.Node, st *state) {
	data, _ := json.Marshal(*st)
	v.SetState(data)
}

/* SCHEDULE */

func totalRounds(k int) int {
	return 2*k - 3
}

// Rounds are named after the messages they carry. Messages of round t are sent
// at the end of step t-1 (prepareOutgoing) and received in step t (handleReceived).

func carriesCandidates(t, k int) bool {
	return t < totalRounds(k) && t%2 == 1
}

func carriesAcks(t int) bool {
	return t%2 == 0 // l is odd, so every even round carries ACKs
}

func carriesAnnouncements(t, k int) bool {
	return t == totalRounds(k)
}

// iterationOf maps both rounds 2i-1 (CANDIDATE) and 2i (ACK) to iteration i.
func iterationOf(t int) int {
	return (t + 1) / 2
}

// numberOfReferees returns ceil(n^(i/(k-1))), at most n-1.
func numberOfReferees(n, i, k int) int {
	d := int(math.Ceil(math.Pow(float64(n), float64(i)/float64(k-1)) - 1e-9)) // 1e-9 absorbs float error
	if d > n-1 {
		d = n - 1
	}
	return d
}

/* COMMUNICATION */

// sendToAllPorts sends nil on ports without a message.
func sendToAllPorts(v lib.Node, outbox map[int]*message) {
	for port := 0; port < v.GetOutChannelsCount(); port++ {
		msg, ok := outbox[port]
		if !ok {
			v.SendMessage(port, nil)
			continue
		}
		data, _ := json.Marshal(*msg)
		log.Println(
			"Node", v.GetIndex(), "sends", msg.Type, "(", msg.ID, ") to node",
			v.GetOutNeighbors()[port].GetIndex())
		v.SendMessage(port, data)
	}
}

func receiveFromAllPorts(v lib.Node) map[int]*message {
	inbox := make(map[int]*message)
	for port := 0; port < v.GetInChannelsCount(); port++ {
		data := v.ReceiveMessage(port)
		if data == nil {
			continue
		}
		var msg message
		json.Unmarshal(data, &msg)
		inbox[port] = &msg
	}
	return inbox
}

/* ALGORITHM */

// portOfHighestCandidate returns -1 if no candidate wrote.
func portOfHighestCandidate(inbox map[int]*message) int {
	ackPort, highestID := -1, -1
	for port, msg := range inbox {
		if msg.ID > highestID {
			ackPort, highestID = port, msg.ID
		}
	}
	return ackPort
}

func eliminateIfMissingAcks(v lib.Node, st *state, inbox map[int]*message, iteration int) {
	if st.Status != survivor {
		return
	}
	acks := len(inbox)
	if acks < st.Referees {
		st.Status = eliminated
		log.Println(
			"Node", v.GetIndex(), "eliminated in iteration", iteration,
			"(", acks, "of", st.Referees, "ACKs )")
	}
}

func decideLeaderFromAnnouncements(v lib.Node, st *state, inbox map[int]*message) {
	maxReceived := -1
	for _, msg := range inbox {
		if msg.ID > maxReceived {
			maxReceived = msg.ID
		}
	}
	if st.Status == survivor && v.GetIndex() > maxReceived {
		st.Status, st.LeaderID = leader, v.GetIndex()
		log.Println("Node", v.GetIndex(), "becomes the leader")
	} else {
		st.Status, st.LeaderID = nonLeader, maxReceived
		log.Println("Node", v.GetIndex(), "is not the leader, leader is", maxReceived)
	}
}

// handleReceived returns the port to ACK next round (or -1) and whether the node finished.
func handleReceived(v lib.Node, st *state, inbox map[int]*message) (int, bool) {
	st.Round++
	receivedRound := st.Round

	switch {
	case carriesCandidates(receivedRound, st.K): // act as a referee
		return portOfHighestCandidate(inbox), false
	case carriesAcks(receivedRound): // act as a candidate
		eliminateIfMissingAcks(v, st, inbox, iterationOf(receivedRound))
		return -1, false
	case carriesAnnouncements(receivedRound, st.K):
		decideLeaderFromAnnouncements(v, st, inbox)
		return -1, true
	}
	panic("unreachable round")
}

func prepareOutgoing(v lib.Node, st *state, ackPort int) map[int]*message {
	nextRound := st.Round + 1
	outbox := make(map[int]*message)

	switch {
	case carriesCandidates(nextRound, st.K):
		if st.Status == survivor {
			st.Referees = numberOfReferees(v.GetSize(), iterationOf(nextRound), st.K)
			for port := 0; port < st.Referees; port++ {
				outbox[port] = &message{Type: msgCandidate, ID: v.GetIndex()}
			}
		}

	case carriesAcks(nextRound):
		if ackPort >= 0 {
			outbox[ackPort] = &message{Type: msgAck, ID: v.GetIndex()}
		}

	case carriesAnnouncements(nextRound, st.K):
		if st.Status == survivor {
			for port := 0; port < v.GetOutChannelsCount(); port++ {
				outbox[port] = &message{Type: msgAnnounce, ID: v.GetIndex()}
			}
		}
	}
	return outbox
}

func initialize(v lib.Node, k int) {
	st := &state{K: k, Status: survivor}
	log.Println("Node", v.GetIndex(), "starts as a survivor")
	sendToAllPorts(v, prepareOutgoing(v, st, -1))
	setState(v, st)
}

// processRound returns true when the node finishes.
func processRound(v lib.Node) bool {
	st := getState(v)
	inbox := receiveFromAllPorts(v)
	ackPort, finish := handleReceived(v, st, inbox)
	if !finish {
		sendToAllPorts(v, prepareOutgoing(v, st, ackPort))
	}
	setState(v, st)
	return finish
}

func run(v lib.Node, k int) {
	v.StartProcessing()
	initialize(v, k)
	v.FinishProcessing(false)

	for finish := false; !finish; {
		v.StartProcessing()
		finish = processRound(v)
		v.FinishProcessing(finish)
	}
}

func check(vertices []lib.Node) {
	maxID := vertices[0].GetIndex()
	for _, v := range vertices {
		if v.GetIndex() > maxID {
			maxID = v.GetIndex()
		}
	}
	leaders := 0
	for _, v := range vertices {
		st := getState(v)
		switch st.Status {
		case leader:
			leaders++
			if v.GetIndex() != maxID {
				panic("Leader is not the node with the maximum ID")
			}
		case nonLeader:
		default:
			panic("Node did not terminate")
		}
		if st.LeaderID != maxID {
			panic("Node does not know the correct leader")
		}
	}
	if leaders != 1 {
		panic("Expected exactly one leader")
	}
}

// Run returns the number of messages and of communication rounds.
func Run(vertices []lib.Node, synchronizer lib.Synchronizer, k int) (int, int) {
	if k < 3 {
		panic("Parameter k must be at least 3")
	}
	for _, v := range vertices {
		log.Println("Node", v.GetIndex(), "about to run")
		go run(v, k)
	}
	synchronizer.Synchronize(0)
	messages, rounds := synchronizer.GetStats()
	check(vertices)
	// the synchronizer also counts the final receive-only round
	log.Println("Communication rounds:", rounds-1, "( l = 2k-3 =", totalRounds(k), ")")
	return messages, rounds - 1
}
