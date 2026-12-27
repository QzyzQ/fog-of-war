package sim

import (
	"fmt"
	"math"
	"math/rand/v2"
	"reflect"
	"testing"
)

const tol = 1e-9

func newRNG(seed uint64) *rand.Rand { return rand.New(rand.NewPCG(seed, seed)) }

func approx(a, b float64) bool { return math.Abs(a-b) <= tol }

// headingDelta returns the signed smallest rotation from a to b, in (-180, 180].
func headingDelta(a, b float64) float64 {
	d := math.Mod(b-a, 360)
	if d > 180 {
		d -= 360
	} else if d <= -180 {
		d += 360
	}
	return d
}

func assertTarget(t *testing.T, got Target, wantX, wantY, wantHeading float64) {
	t.Helper()
	if !approx(got.X, wantX) || !approx(got.Y, wantY) {
		t.Errorf("position = (%.12f, %.12f), want (%.12f, %.12f)", got.X, got.Y, wantX, wantY)
	}
	if !approx(got.Heading, wantHeading) {
		t.Errorf("heading = %.12f, want %.12f", got.Heading, wantHeading)
	}
}

// --- Move: direction and distance (compass convention, D-020) ---

func TestMoveFollowsCompassHeading(t *testing.T) {
	const size, c, speed, dt = 10000.0, 5000.0, 10.0, 1.0
	d := 10 / math.Sqrt2
	cases := []struct {
		heading      float64
		wantX, wantY float64
	}{
		{0, c, c + 10},      // north is +y
		{90, c + 10, c},     // east is +x
		{180, c, c - 10},    // south is -y
		{270, c - 10, c},    // west is -x
		{45, c + d, c + d},  // north-east
		{135, c + d, c - d}, // south-east
		{225, c - d, c - d}, // south-west
		{315, c - d, c + d}, // north-west
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("heading_%v", tc.heading), func(t *testing.T) {
			in := Target{ID: "T1", X: c, Y: c, Heading: tc.heading, Speed: speed}
			got := Move(in, dt, size)
			assertTarget(t, got, tc.wantX, tc.wantY, tc.heading)
		})
	}
}

func TestMoveTravelsExactlySpeedTimesDt(t *testing.T) {
	cases := []struct{ heading, speed, dt float64 }{
		{123, 17, 0.5},
		{10, 5, 1},
		{301.7, 20, 2.25},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("h%v_s%v_dt%v", tc.heading, tc.speed, tc.dt), func(t *testing.T) {
			in := Target{X: 5000, Y: 5000, Heading: tc.heading, Speed: tc.speed}
			got := Move(in, tc.dt, 10000)
			dist := math.Hypot(got.X-in.X, got.Y-in.Y)
			if !approx(dist, tc.speed*tc.dt) {
				t.Errorf("moved %.12f m, want %.12f", dist, tc.speed*tc.dt)
			}
		})
	}
}

func TestMovePreservesIDAndSpeed(t *testing.T) {
	in := Target{ID: "T7", X: 5000, Y: 5000, Heading: 33, Speed: 12.5}
	got := Move(in, 1, 10000)
	if got.ID != "T7" || got.Speed != 12.5 {
		t.Errorf("got ID=%q Speed=%v, want ID=\"T7\" Speed=12.5", got.ID, got.Speed)
	}
}

func TestMoveWithZeroSpeedOrZeroDtDoesNotMove(t *testing.T) {
	cases := []struct {
		name      string
		speed, dt float64
	}{
		{"zero speed", 0, 1},
		{"zero dt", 15, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := Target{ID: "T1", X: 1234.5, Y: 6789.25, Heading: 77, Speed: tc.speed}
			got := Move(in, tc.dt, 10000)
			if got != in {
				t.Errorf("Move = %+v, want unchanged %+v", got, in)
			}
		})
	}
}

// --- Move: edge reflection ---

func TestMoveReflectsOffEdges(t *testing.T) {
	const size, speed = 100.0, 5.0
	s30 := 5 * math.Sin(30*math.Pi/180) // 2.5
	c30 := 5 * math.Cos(30*math.Pi/180) // ~4.330
	cases := []struct {
		name                  string
		x, y, heading         float64
		wantX, wantY, wantHdg float64
	}{
		{"left edge, heading west", 2, 50, 270, 3, 50, 90},
		{"right edge, heading east", 98, 50, 90, 97, 50, 270},
		{"bottom edge, heading south", 50, 2, 180, 50, 3, 0},
		{"top edge, heading north", 50, 98, 0, 50, 97, 180},
		// heading 240 (south-west): x-reflection gives 360-240 = 120 (south-east)
		{"left edge, oblique", 2, 50, 240, -(2 - c30), 50 - s30, 120},
		// heading 60 (north-east): x-reflection gives 360-60 = 300 (north-west)
		{"right edge, oblique", 98, 50, 60, 2*size - (98 + c30), 50 + s30, 300},
		// heading 150 (south-east): y-reflection gives 180-150 = 30 (north-east)
		{"bottom edge, oblique", 50, 2, 150, 50 + s30, -(2 - c30), 30},
		// heading 30 (north-east): y-reflection gives 180-30 = 150 (south-east)
		{"top edge, oblique", 50, 98, 30, 50 + s30, 2*size - (98 + c30), 150},
		// heading 330 (north-west): y-reflection gives 180-330 = -150 -> 210
		{"top edge, result needs normalizing", 50, 98, 330, 50 - s30, 2*size - (98 + c30), 210},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := Target{X: tc.x, Y: tc.y, Heading: tc.heading, Speed: speed}
			got := Move(in, 1, size)
			assertTarget(t, got, tc.wantX, tc.wantY, tc.wantHdg)
		})
	}
}

func TestMoveReflectsBothAxesOnCornerHit(t *testing.T) {
	const size = 100.0
	step := 5 / math.Sqrt2
	cases := []struct {
		name                  string
		x, y, heading         float64
		wantX, wantY, wantHdg float64
	}{
		{"top-right", 98, 98, 45, 2*size - (98 + step), 2*size - (98 + step), 225},
		{"bottom-left", 2, 2, 225, -(2 - step), -(2 - step), 45},
		{"top-left", 2, 98, 315, -(2 - step), 2*size - (98 + step), 135},
		{"bottom-right", 98, 2, 135, 2*size - (98 + step), -(2 - step), 315},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := Target{X: tc.x, Y: tc.y, Heading: tc.heading, Speed: 5}
			got := Move(in, 1, size)
			assertTarget(t, got, tc.wantX, tc.wantY, tc.wantHdg)
		})
	}
}

func TestMoveDoesNotReflectOnExactBoundary(t *testing.T) {
	const size = 100.0
	cases := []struct {
		name                  string
		x, y, heading         float64
		wantX, wantY, wantHdg float64
	}{
		{"lands on x=size", 95, 50, 90, 100, 50, 90},
		{"lands on x=0", 5, 50, 270, 0, 50, 270},
		{"lands on y=size", 50, 95, 0, 50, 100, 0},
		{"lands on y=0", 50, 5, 180, 50, 0, 180},
		{"slides along x=0", 0, 50, 0, 0, 55, 0},
		{"slides along x=size", 100, 50, 0, 100, 55, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			in := Target{X: tc.x, Y: tc.y, Heading: tc.heading, Speed: 5}
			got := Move(in, 1, size)
			assertTarget(t, got, tc.wantX, tc.wantY, tc.wantHdg)
		})
	}
}

// --- NormalizeHeading ---

func TestNormalizeHeadingMapsIntoZeroTo360(t *testing.T) {
	cases := []struct{ in, want float64 }{
		{0, 0},
		{90, 90},
		{359.999, 359.999},
		{360, 0},
		{720, 0},
		{725, 5},
		{-90, 270},
		{-360, 0},
		{-0.5, 359.5},
		{-725, 355},
	}
	for _, tc := range cases {
		t.Run(fmt.Sprintf("%v", tc.in), func(t *testing.T) {
			if got := NormalizeHeading(tc.in); !approx(got, tc.want) {
				t.Errorf("NormalizeHeading(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}

// A naive math.Mod(h,360)+360 returns exactly 360 for tiny negatives,
// because 360 - 1e-14 rounds to 360 in float64. The contract is [0,360).
func TestNormalizeHeadingNeverReturns360ForTinyNegatives(t *testing.T) {
	for _, in := range []float64{-1e-14, -1e-300, math.Copysign(0, -1)} {
		got := NormalizeHeading(in)
		if !(got >= 0 && got < 360) {
			t.Errorf("NormalizeHeading(%v) = %v, want a value in [0,360)", in, got)
		}
	}
}

// --- Step ---

func centerWorld(n int, heading, speed float64) *World {
	w := &World{Size: 10000}
	for i := 0; i < n; i++ {
		w.Targets = append(w.Targets, Target{
			ID: fmt.Sprintf("T%d", i+1), X: 5000, Y: 5000, Heading: heading, Speed: speed,
		})
	}
	return w
}

func TestStepIncrementsTick(t *testing.T) {
	w := centerWorld(1, 0, 10)
	rng := newRNG(1)
	for i := int64(1); i <= 3; i++ {
		w.Step(1, rng)
		if w.Tick != i {
			t.Fatalf("after %d steps Tick = %d, want %d", i, w.Tick, i)
		}
	}
}

func TestStepMovesEachTargetBySpeedTimesDt(t *testing.T) {
	w := centerWorld(3, 90, 0)
	for i := range w.Targets {
		w.Targets[i].Speed = float64(5 + 5*i) // 5, 10, 15
	}
	before := append([]Target(nil), w.Targets...)
	w.Step(1, newRNG(2))
	for i, b := range before {
		a := w.Targets[i]
		dist := math.Hypot(a.X-b.X, a.Y-b.Y)
		if !approx(dist, b.Speed) {
			t.Errorf("%s moved %.12f m in one 1s step, want %.12f", b.ID, dist, b.Speed)
		}
	}
}

// Targets sit in the center and dt is tiny, so they never reach an edge and
// every heading change comes from a random turn.
func runTurnObservation(t *testing.T, seed uint64, targets, ticks int) (turns int, deltas []float64) {
	t.Helper()
	w := centerWorld(targets, 10, 5) // start near 0 so wraparound is exercised
	rng := newRNG(seed)
	for k := 0; k < ticks; k++ {
		before := append([]Target(nil), w.Targets...)
		w.Step(0.001, rng)
		if len(w.Targets) != targets {
			t.Fatalf("Step changed target count to %d", len(w.Targets))
		}
		for i, b := range before {
			if w.Targets[i].Heading != b.Heading {
				turns++
				deltas = append(deltas, headingDelta(b.Heading, w.Targets[i].Heading))
			}
		}
	}
	return turns, deltas
}

func TestStepTurnsAreWithinMaxTurnDeg(t *testing.T) {
	_, deltas := runTurnObservation(t, 42, 10, 1000)
	if len(deltas) == 0 {
		t.Fatal("no turns observed in 10000 target-ticks")
	}
	for _, d := range deltas {
		if math.Abs(d) > MaxTurnDeg+tol {
			t.Fatalf("turn of %v degrees exceeds ±%v", d, MaxTurnDeg)
		}
	}
}

func TestStepTurnsGoBothWaysAndUseTheFullRange(t *testing.T) {
	_, deltas := runTurnObservation(t, 42, 10, 1000)
	if len(deltas) == 0 {
		t.Fatal("no turns observed in 10000 target-ticks")
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, d := range deltas {
		lo, hi = math.Min(lo, d), math.Max(hi, d)
	}
	if lo > -40 || hi < 40 {
		t.Errorf("turn deltas span [%v, %v], want roughly [-45, 45]", lo, hi)
	}
}

func TestStepTurnFrequencyIsRoughlyTurnProb(t *testing.T) {
	const targets, ticks = 10, 1000
	turns, _ := runTurnObservation(t, 7, targets, ticks)
	frac := float64(turns) / float64(targets*ticks)
	// Expected 0.1 with std dev ~0.003; the window is deliberately generous.
	if frac < 0.07 || frac > 0.13 {
		t.Errorf("turn fraction = %.4f, want about %v", frac, TurnProb)
	}
}

func TestStepNeverChangesSpeed(t *testing.T) {
	w := NewWorld(10, 200, newRNG(3)) // small map: lots of bounces
	if len(w.Targets) != 10 {
		t.Fatalf("NewWorld returned %d targets, want 10", len(w.Targets))
	}
	speeds := make([]float64, len(w.Targets))
	for i, tg := range w.Targets {
		speeds[i] = tg.Speed
	}
	rng := newRNG(4)
	for k := 0; k < 2000; k++ {
		w.Step(1, rng)
		for i, tg := range w.Targets {
			if tg.Speed != speeds[i] {
				t.Fatalf("tick %d: %s speed changed from %v to %v", k, tg.ID, speeds[i], tg.Speed)
			}
		}
	}
}

// --- Determinism ---

func runSeeded(seed uint64, steps int) *World {
	rng := newRNG(seed)
	w := NewWorld(8, 10000, rng)
	for i := 0; i < steps; i++ {
		w.Step(1, rng)
	}
	return w
}

func TestSameSeedProducesIdenticalWorlds(t *testing.T) {
	a, b := runSeeded(42, 500), runSeeded(42, 500)
	if len(a.Targets) != 8 {
		t.Fatalf("world has %d targets, want 8", len(a.Targets))
	}
	if !reflect.DeepEqual(a, b) {
		t.Errorf("same seed gave different worlds:\n%+v\n%+v", a, b)
	}
}

func TestDifferentSeedsProduceDifferentWorlds(t *testing.T) {
	a, b := runSeeded(42, 500), runSeeded(43, 500)
	if reflect.DeepEqual(a.Targets, b.Targets) {
		t.Errorf("seeds 42 and 43 gave identical targets: %+v", a.Targets)
	}
}

// --- NewWorld ---

func TestNewWorldCreatesNTargetsWithSequentialIDs(t *testing.T) {
	w := NewWorld(12, 10000, newRNG(5))
	if len(w.Targets) != 12 {
		t.Fatalf("got %d targets, want 12", len(w.Targets))
	}
	for i, tg := range w.Targets {
		if want := fmt.Sprintf("T%d", i+1); tg.ID != want {
			t.Errorf("Targets[%d].ID = %q, want %q", i, tg.ID, want)
		}
	}
}

func TestNewWorldSetsSizeAndStartsAtTickZero(t *testing.T) {
	w := NewWorld(3, 2500, newRNG(6))
	if w.Size != 2500 || w.Tick != 0 {
		t.Errorf("Size=%v Tick=%d, want Size=2500 Tick=0", w.Size, w.Tick)
	}
}

func TestNewWorldFieldsAreInRange(t *testing.T) {
	const size = 1000.0
	w := NewWorld(200, size, newRNG(7))
	if len(w.Targets) != 200 {
		t.Fatalf("got %d targets, want 200", len(w.Targets))
	}
	for _, tg := range w.Targets {
		if tg.X < 0 || tg.X > size || tg.Y < 0 || tg.Y > size {
			t.Errorf("%s position (%v, %v) outside [0, %v]", tg.ID, tg.X, tg.Y, size)
		}
		if tg.Heading < 0 || tg.Heading >= 360 {
			t.Errorf("%s heading %v outside [0, 360)", tg.ID, tg.Heading)
		}
		if tg.Speed < MinSpeed || tg.Speed > MaxSpeed {
			t.Errorf("%s speed %v outside [%v, %v]", tg.ID, tg.Speed, MinSpeed, MaxSpeed)
		}
	}
}

// --- Long-run invariants ---

func TestLongRunKeepsPositionsOnMapAndHeadingsNormalized(t *testing.T) {
	const size = 500.0 // small enough that every target bounces many times
	rng := newRNG(8)
	w := NewWorld(20, size, rng)
	if len(w.Targets) != 20 {
		t.Fatalf("got %d targets, want 20", len(w.Targets))
	}
	for k := 0; k < 5000; k++ {
		w.Step(1, rng)
		for _, tg := range w.Targets {
			if tg.X < 0 || tg.X > size || tg.Y < 0 || tg.Y > size {
				t.Fatalf("tick %d: %s at (%v, %v) left the map [0, %v]", w.Tick, tg.ID, tg.X, tg.Y, size)
			}
			if tg.Heading < 0 || tg.Heading >= 360 {
				t.Fatalf("tick %d: %s heading %v outside [0, 360)", w.Tick, tg.ID, tg.Heading)
			}
		}
	}
}

// --- Added after QA review ---

// The turn must be applied before the move, so a target travels along its new
// heading during the tick it turns. Moving 100 m per tick from the center makes
// the heading used for the move visible in the position.
func TestStepAppliesTurnBeforeMove(t *testing.T) {
	const size, dt = 10000.0, 10.0
	w := centerWorld(1, 0, 10)
	rng := newRNG(11)
	for k := 0; k < 1000; k++ {
		before := w.Targets[0]
		w.Step(dt, rng)
		if len(w.Targets) != 1 {
			t.Fatalf("Step changed target count to %d", len(w.Targets))
		}
		after := w.Targets[0]
		if after.Heading == before.Heading {
			continue
		}
		turned := before
		turned.Heading = after.Heading
		want := Move(turned, dt, size)
		if !approx(after.X, want.X) || !approx(after.Y, want.Y) {
			t.Fatalf("tick %d: turned %v -> %v, position (%v, %v), want (%v, %v) from moving along the new heading",
				k, before.Heading, after.Heading, after.X, after.Y, want.X, want.Y)
		}
		return
	}
	t.Fatal("no turn observed in 1000 ticks")
}

func TestNewWorldValuesAreSpreadAcrossTheirRanges(t *testing.T) {
	const size = 10000.0
	w := NewWorld(200, size, newRNG(12))
	if len(w.Targets) != 200 {
		t.Fatalf("got %d targets, want 200", len(w.Targets))
	}
	span := func(get func(Target) float64) float64 {
		lo, hi := math.Inf(1), math.Inf(-1)
		for _, tg := range w.Targets {
			lo, hi = math.Min(lo, get(tg)), math.Max(hi, get(tg))
		}
		return hi - lo
	}
	if s := span(func(t Target) float64 { return t.X }); s <= 0.8*size {
		t.Errorf("X spans %v m, want more than %v", s, 0.8*size)
	}
	if s := span(func(t Target) float64 { return t.Y }); s <= 0.8*size {
		t.Errorf("Y spans %v m, want more than %v", s, 0.8*size)
	}
	if s := span(func(t Target) float64 { return t.Heading }); s <= 300 {
		t.Errorf("headings span %v degrees, want more than 300", s)
	}
	if s := span(func(t Target) float64 { return t.Speed }); s <= 12 {
		t.Errorf("speeds span %v m/s, want more than 12", s)
	}
}

// Golden run: pins the order in which NewWorld and Step draw random numbers,
// so a seed logged at startup replays the exact same world. Values were
// recorded from the first implementation. If the draw order is changed on
// purpose, re-record them (and note it in the decision log).
func TestSeededRunMatchesGoldenValues(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 1))
	w := NewWorld(3, 10000, rng)
	for i := 0; i < 10; i++ {
		w.Step(1, rng)
	}
	want := []Target{
		{ID: "T1", X: 3287.8574112865108, Y: 9229.2574681372844, Heading: 317.89171119000792, Speed: 17.350036202350136},
		{ID: "T2", X: 4619.9152490044098, Y: 9569.9825598174193, Heading: 284.35392513568553, Speed: 16.77844903502422},
		{ID: "T3", X: 5988.0602734027589, Y: 4250.6350494223843, Heading: 79.75518167345561, Speed: 12.439594461691676},
	}
	if w.Tick != 10 {
		t.Errorf("Tick = %d, want 10", w.Tick)
	}
	if len(w.Targets) != len(want) {
		t.Fatalf("got %d targets, want %d", len(w.Targets), len(want))
	}
	for i, g := range w.Targets {
		e := want[i]
		if g.ID != e.ID || !approx(g.X, e.X) || !approx(g.Y, e.Y) || !approx(g.Heading, e.Heading) || !approx(g.Speed, e.Speed) {
			t.Errorf("Targets[%d] = %+v, want %+v", i, g, e)
		}
	}
}
