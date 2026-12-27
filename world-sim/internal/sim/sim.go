// Package sim holds the pure ground-truth simulation: no NATS, no clock,
// no global randomness (see D-021).
package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
)

const (
	MinSpeed   = 5.0  // m/s
	MaxSpeed   = 20.0 // m/s
	TurnProb   = 0.1  // per tick
	MaxTurnDeg = 45.0
)

// Target is one hidden ground-truth object.
type Target struct {
	ID      string  `json:"id"`
	X       float64 `json:"x"`
	Y       float64 `json:"y"`
	Heading float64 `json:"heading"` // compass degrees: 0=north(+y), 90=east(+x), clockwise, in [0,360)
	Speed   float64 `json:"speed"`   // m/s
}

// World is the full ground-truth state.
type World struct {
	Size    float64 // square map side in meters; valid positions are [0, Size] inclusive
	Tick    int64   // number of Steps taken; starts at 0
	Targets []Target
}

// NewWorld creates n targets with IDs "T1".."Tn", uniform random X,Y in
// [0,size], heading in [0,360), speed in [MinSpeed,MaxSpeed].
func NewWorld(n int, size float64, rng *rand.Rand) *World {
	w := &World{Size: size}
	for i := 1; i <= n; i++ {
		w.Targets = append(w.Targets, Target{
			ID:      fmt.Sprintf("T%d", i),
			X:       rng.Float64() * size,
			Y:       rng.Float64() * size,
			Heading: rng.Float64() * 360,
			Speed:   MinSpeed + rng.Float64()*(MaxSpeed-MinSpeed),
		})
	}
	return w
}

// Move advances t in a straight line by Speed*dt along Heading, then
// reflects off the map edges.
//
// Reflection happens at most once per axis, so this assumes one step
// (Speed*dt) is shorter than the map side. At 20 m/s and 1 s ticks on a
// 10 km map that holds by a wide margin.
func Move(t Target, dt, size float64) Target {
	rad := t.Heading * math.Pi / 180
	dist := t.Speed * dt
	// Compass convention (D-020): 0° is +y and angles go clockwise,
	// so sin gives the x part and cos gives the y part.
	t.X += dist * math.Sin(rad)
	t.Y += dist * math.Cos(rad)

	// Mirror the overshoot back inside the map and flip the heading.
	// Landing exactly on an edge (0 or size) is on the map: no bounce.
	if t.X < 0 {
		t.X = -t.X
		t.Heading = 360 - t.Heading // left/right wall mirrors east-west
	} else if t.X > size {
		t.X = 2*size - t.X
		t.Heading = 360 - t.Heading
	}
	if t.Y < 0 {
		t.Y = -t.Y
		t.Heading = 180 - t.Heading // top/bottom wall mirrors north-south
	} else if t.Y > size {
		t.Y = 2*size - t.Y
		t.Heading = 180 - t.Heading
	}
	t.Heading = NormalizeHeading(t.Heading)
	return t
}

// NormalizeHeading maps any finite angle in degrees to [0,360).
func NormalizeHeading(h float64) float64 {
	h = math.Mod(h, 360) // result has the sign of h, in (-360, 360)
	if h < 0 {
		h += 360
	}
	// For a tiny negative h (like -1e-14), h+360 rounds to exactly 360.
	// The range is [0,360), so wrap it to 0 (D-024).
	if h >= 360 {
		h = 0
	}
	return h
}

// Step applies random turns, moves every target, and increments Tick.
func (w *World) Step(dt float64, rng *rand.Rand) {
	for i := range w.Targets {
		// Index into the slice (not a range copy) so the update sticks.
		t := &w.Targets[i]
		if rng.Float64() < TurnProb {
			turn := (rng.Float64()*2 - 1) * MaxTurnDeg // uniform in [-45, 45)
			t.Heading = NormalizeHeading(t.Heading + turn)
		}
		*t = Move(*t, dt, w.Size)
	}
	w.Tick++
}
