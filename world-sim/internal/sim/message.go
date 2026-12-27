package sim

// TruthMessage is the payload published on truth.targets.
type TruthMessage struct {
	Tick    int64    `json:"tick"`
	TS      int64    `json:"ts"` // Unix ms
	Targets []Target `json:"targets"`
}

// NewTruthMessage snapshots w. The targets are copied, so mutating the
// world afterward must not change the message.
func NewTruthMessage(w *World, tsMillis int64) TruthMessage {
	// make always returns a non-nil slice, so zero targets marshal as []
	// rather than null (D-026). copy gives the message its own backing array.
	targets := make([]Target, len(w.Targets))
	copy(targets, w.Targets)
	return TruthMessage{Tick: w.Tick, TS: tsMillis, Targets: targets}
}
