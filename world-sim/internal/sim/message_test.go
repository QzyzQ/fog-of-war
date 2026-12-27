package sim

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

func sampleWorld() *World {
	return &World{
		Size: 10000,
		Tick: 42,
		Targets: []Target{
			{ID: "T1", X: 1200.5, Y: 3400, Heading: 90, Speed: 12},
			{ID: "T2", X: 10, Y: 20, Heading: 270.25, Speed: 5},
		},
	}
}

func keys(m map[string]any) []string {
	var ks []string
	for k := range m {
		ks = append(ks, k)
	}
	sort.Strings(ks)
	return ks
}

func TestTruthMessageJSONUsesSpecFieldNames(t *testing.T) {
	msg := NewTruthMessage(sampleWorld(), 1767000000000)
	raw, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if got, want := keys(top), []string{"targets", "tick", "ts"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("top-level keys = %v, want %v (json: %s)", got, want, raw)
	}
	targets, ok := top["targets"].([]any)
	if !ok || len(targets) != 2 {
		t.Fatalf("targets = %v, want an array of 2 (json: %s)", top["targets"], raw)
	}
	first, ok := targets[0].(map[string]any)
	if !ok {
		t.Fatalf("targets[0] is %T, want an object", targets[0])
	}
	if got, want := keys(first), []string{"heading", "id", "speed", "x", "y"}; !reflect.DeepEqual(got, want) {
		t.Errorf("target keys = %v, want %v", got, want)
	}
}

func TestTruthMessageJSONCarriesTickTimestampAndTargetValues(t *testing.T) {
	msg := NewTruthMessage(sampleWorld(), 1767000000000)
	raw, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var top map[string]any
	if err := json.Unmarshal(raw, &top); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if top["tick"] != float64(42) || top["ts"] != float64(1767000000000) {
		t.Errorf("tick=%v ts=%v, want 42 and 1767000000000", top["tick"], top["ts"])
	}
	targets, _ := top["targets"].([]any)
	if len(targets) != 2 {
		t.Fatalf("got %d targets, want 2 (json: %s)", len(targets), raw)
	}
	want := map[string]any{"id": "T1", "x": 1200.5, "y": 3400.0, "heading": 90.0, "speed": 12.0}
	if !reflect.DeepEqual(targets[0], want) {
		t.Errorf("targets[0] = %v, want %v", targets[0], want)
	}
}

func TestNewTruthMessageCopiesTargets(t *testing.T) {
	w := sampleWorld()
	msg := NewTruthMessage(w, 1)
	if len(msg.Targets) != 2 {
		t.Fatalf("message has %d targets, want 2", len(msg.Targets))
	}
	w.Targets[0].X = 9999
	w.Targets = append(w.Targets, Target{ID: "T3"})
	w.Tick = 43
	if msg.Targets[0].X != 1200.5 {
		t.Errorf("mutating the world changed the message: X = %v, want 1200.5", msg.Targets[0].X)
	}
	if len(msg.Targets) != 2 || msg.Tick != 42 {
		t.Errorf("message changed after world mutation: %d targets, tick %d", len(msg.Targets), msg.Tick)
	}
}

// Empty lists always serialize as [] in JSON, never null, so clients can
// iterate without a null check.
func TestTruthMessageEmptyTargetsSerializeAsEmptyArray(t *testing.T) {
	cases := []struct {
		name    string
		targets []Target
	}{
		{"nil targets", nil},
		{"empty non-nil targets", []Target{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			w := &World{Size: 10000, Tick: 3, Targets: tc.targets}
			raw, err := json.Marshal(NewTruthMessage(w, 1))
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			if !strings.Contains(string(raw), `"targets":[]`) {
				t.Errorf(`json = %s, want it to contain "targets":[]`, raw)
			}
		})
	}
}
