package sync_luby_b

import (
	"encoding/json"
	"fmt"
	"log"
	"math/rand"

	"github.com/krzysztof-turowski/distributed-framework/lib"
)

type statusType string

const (
	unknown statusType = "unknown"
	inMIS   statusType = "in MIS"
	notMIS  statusType = "not in MIS"
)

type state struct {
	Phase  int
	Status statusType
	Marked bool
	Degree int
	Active []bool
}

type message struct {
	Degree int
}

func loadState(v lib.Node) state {
	var s state
	json.Unmarshal(v.GetState(), &s)
	return s
}

func saveState(v lib.Node, s state) {
	data, _ := json.Marshal(s)
	v.SetState(data)
}

func receive(v lib.Node, s state) map[int]message {
	received := make(map[int]message)
	for i, active := range s.Active {
		if !active {
			continue
		}
		if data := v.ReceiveMessage(i); data != nil {
			var m message
			json.Unmarshal(data, &m)
			received[i] = m
		}
	}
	return received
}

func send(v lib.Node, s state, m *message, what string) {
	for i, active := range s.Active {
		if !active {
			continue
		}
		if m == nil {
			v.SendMessage(i, nil)
			continue
		}
		data, _ := json.Marshal(*m)
		log.Println("Node", v.GetIndex(), "sends", what, "to", v.GetOutNeighbors()[i].GetIndex())
		v.SendMessage(i, data)
	}
}

func process(v lib.Node, round int, rng *rand.Rand) bool {
	s := loadState(v)
	var received map[int]message
	if round > 0 {
		received = receive(v, s)
	}
	var out *message
	switch round % 3 {
	case 0:
		for i := range received {
			s.Active[i] = false
		}
		if s.Status != unknown {
			log.Println("Node", v.GetIndex(), "is", s.Status, "after phase", s.Phase)
			saveState(v, s)
			return true
		}
		s.Phase, s.Degree = s.Phase+1, 0
		for _, active := range s.Active {
			if active {
				s.Degree++
			}
		}
		s.Marked = s.Degree == 0 || rng.Float64() < 1/float64(2*s.Degree)
		if s.Marked {
			out = &message{Degree: s.Degree}
		}
		send(v, s, out, fmt.Sprintf("mark (degree %d)", s.Degree))
	case 1:
		if s.Marked {
			s.Status = inMIS
			for _, m := range received {
				if m.Degree >= s.Degree {
					s.Status = unknown
				}
			}
		}
		if s.Status == inMIS {
			out = &message{}
		}
		send(v, s, out, "joined")
	case 2:
		if s.Status == unknown && len(received) > 0 {
			s.Status = notMIS
		}
		if s.Status != unknown {
			out = &message{}
		}
		send(v, s, out, "removed")
	}
	saveState(v, s)
	return false
}

func run(v lib.Node) {
	rng := rand.New(rand.NewSource(int64(v.GetIndex())))
	active := make([]bool, v.GetOutChannelsCount())
	for i := range active {
		active[i] = true
	}
	saveState(v, state{Status: unknown, Active: active})
	for round, finish := 0, false; !finish; round++ {
		v.StartProcessing()
		finish = process(v, round, rng)
		v.FinishProcessing(finish)
	}
}

func check(vertices []lib.Node) {
	for _, v := range vertices {
		s, neighborsInMIS := loadState(v), 0
		for _, u := range v.GetOutNeighbors() {
			if loadState(u).Status == inMIS {
				neighborsInMIS++
			}
		}
		switch {
		case s.Status == inMIS && neighborsInMIS > 0:
			panic(fmt.Sprint("Node ", v.GetIndex(), " is in MIS together with its neighbor"))
		case s.Status == notMIS && neighborsInMIS == 0:
			panic(fmt.Sprint("Node ", v.GetIndex(), " is not in MIS and has no neighbor in MIS"))
		case s.Status != inMIS && s.Status != notMIS:
			panic(fmt.Sprint("Node ", v.GetIndex(), " has status ", s.Status))
		}
	}
}

func RunGraph(vertices []lib.Node, synchronizer lib.Synchronizer) (int, int) {
	for _, v := range vertices {
		go run(v)
	}
	synchronizer.Synchronize(0)
	check(vertices)
	return synchronizer.GetStats()
}

func Run(n int, p float64) (int, int) {
	return RunGraph(lib.BuildSynchronizedRandomGraph(n, p))
}
