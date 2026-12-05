package queueing

import (
	"math"
	"math/rand/v2"
)

const channelCount = 2

// traceLimit — сколько первых изменений состояния уходит на график N(t).
const traceLimit = 200

const (
	eventFirstArrival = iota
	eventSecondArrival
	eventCompletion
)

// channel — занятый канал: first показывает, какую заявку он обслуживает.
type channel struct {
	busy   bool
	first  bool
	finish float64
}

type simulation struct {
	stateTime       [stateCount]float64
	completedFirst  int
	completedSecond int
	arrivalsFirst   int
	arrivalsSecond  int
	rejectedFirst   int
	rejectedSecond  int
	preempted       int
	trace           []TracePoint
}

// simulate прогоняет процесс до момента req.Duration модельного времени.
// Здесь только события: поступления заявок обоих типов и окончания обслуживания.
func simulate(req QueueingRequest, rng *rand.Rand) simulation {
	var sim simulation
	sim.trace = make([]TracePoint, 0, traceLimit)
	sim.trace = append(sim.trace, TracePoint{Time: 0})
	var channels [channelCount]channel

	now := 0.0
	nextFirst := exponential(rng, req.Lambda1)
	nextSecond := exponential(rng, req.Lambda2)
	current := state00

	for {
		when, event, ch := earliest(nextFirst, nextSecond, channels)
		if when > req.Duration {
			sim.stateTime[current] += req.Duration - now
			break
		}
		sim.stateTime[current] += when - now
		now = when

		switch event {
		case eventFirstArrival:
			sim.arrivalsFirst++
			if free := freeChannel(channels); free >= 0 {
				c := &channels[free]
				c.busy, c.first, c.finish = true, true, now+exponential(rng, req.Mu)
			} else if victim := channelServing(channels, false); victim >= 0 {
				// Вытесняем заявку второго типа: она уходит недообслуженной.
				sim.preempted++
				c := &channels[victim]
				c.first = true
				c.finish = now + exponential(rng, req.Mu)
			} else {
				sim.rejectedFirst++
			}
			nextFirst = now + exponential(rng, req.Lambda1)
		case eventSecondArrival:
			sim.arrivalsSecond++
			if free := freeChannel(channels); free >= 0 {
				c := &channels[free]
				c.busy, c.first, c.finish = true, false, now+exponential(rng, req.Mu)
			} else {
				sim.rejectedSecond++
			}
			nextSecond = now + exponential(rng, req.Lambda2)
		case eventCompletion:
			if channels[ch].first {
				sim.completedFirst++
			} else {
				sim.completedSecond++
			}
			channels[ch] = channel{}
		}

		next := stateIndex(channels)
		if next != current {
			current = next
			if len(sim.trace) < traceLimit {
				sim.trace = append(sim.trace, TracePoint{
					Time:   now,
					First:  states[current].First,
					Second: states[current].Second,
					Slots:  channelSlots(channels),
				})
			}
		}
	}

	return sim
}

func (s simulation) metrics(duration float64) Metrics {
	busy := 0.0
	for i, t := range s.stateTime {
		busy += float64(states[i].First+states[i].Second) * (t / duration)
	}
	return Metrics{
		RejectFirst:  ratio(s.rejectedFirst, s.arrivalsFirst),
		RejectSecond: ratio(s.rejectedSecond, s.arrivalsSecond),
		ServedFirst:  float64(s.completedFirst) / duration,
		ServedSecond: float64(s.completedSecond) / duration,
		BusyChannels: busy,
	}
}

// earliest возвращает ближайшее событие: когда оно наступит, его вид и канал
// (номер канала важен только для окончания обслуживания).
func earliest(nextFirst, nextSecond float64, channels [channelCount]channel) (when float64, event, ch int) {
	when, event, ch = nextFirst, eventFirstArrival, -1
	if nextSecond < when {
		when, event = nextSecond, eventSecondArrival
	}
	for i, c := range channels {
		if c.busy && c.finish < when {
			when, event, ch = c.finish, eventCompletion, i
		}
	}
	return when, event, ch
}

func freeChannel(channels [channelCount]channel) int {
	for i, c := range channels {
		if !c.busy {
			return i
		}
	}
	return -1
}

func channelServing(channels [channelCount]channel, first bool) int {
	for i, c := range channels {
		if c.busy && c.first == first {
			return i
		}
	}
	return -1
}

// channelSlots — чем занят каждый канал: 0 свободен, 1 заявка I, 2 заявка II.
func channelSlots(channels [channelCount]channel) [channelCount]int {
	var slots [channelCount]int
	for i, c := range channels {
		if !c.busy {
			continue
		}
		if c.first {
			slots[i] = 1
		} else {
			slots[i] = 2
		}
	}
	return slots
}

// stateIndex возвращает номер состояния по числу занятых каналов каждого типа.
func stateIndex(channels [channelCount]channel) int {
	first, second := 0, 0
	for _, c := range channels {
		if !c.busy {
			continue
		}
		if c.first {
			first++
		} else {
			second++
		}
	}
	for i, s := range states {
		if s.First == first && s.Second == second {
			return i
		}
	}
	return state00
}

// exponential — обратное преобразование: y = -ln(1-u)/rate.
func exponential(rng *rand.Rand, rate float64) float64 {
	return -math.Log(1-rng.Float64()) / rate
}

func ratio(part, total int) float64 {
	if total == 0 {
		return 0
	}
	return float64(part) / float64(total)
}
