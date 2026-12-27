package config

import (
	"strings"
	"testing"
	"time"
)

func env(vars map[string]string) func(string) string {
	return func(k string) string { return vars[k] }
}

func TestLoadUsesDefaultsWhenEnvIsEmpty(t *testing.T) {
	got, err := Load(env(nil))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	want := Config{
		NATSURL:     "nats://localhost:4222",
		TargetCount: 8,
		Tick:        1000 * time.Millisecond,
		MapSize:     10000,
	}
	if got != want {
		t.Errorf("Load() = %+v, want %+v", got, want)
	}
}

func TestLoadParsesEachVariable(t *testing.T) {
	cases := []struct {
		name  string
		vars  map[string]string
		check func(Config) bool
	}{
		{"NATS_URL", map[string]string{"NATS_URL": "nats://nats:4222"},
			func(c Config) bool { return c.NATSURL == "nats://nats:4222" }},
		{"TARGET_COUNT", map[string]string{"TARGET_COUNT": "5"},
			func(c Config) bool { return c.TargetCount == 5 }},
		{"TARGET_COUNT min", map[string]string{"TARGET_COUNT": "1"},
			func(c Config) bool { return c.TargetCount == 1 }},
		{"TARGET_COUNT max", map[string]string{"TARGET_COUNT": "1000"},
			func(c Config) bool { return c.TargetCount == 1000 }},
		{"TICK_MS", map[string]string{"TICK_MS": "250"},
			func(c Config) bool { return c.Tick == 250*time.Millisecond }},
		{"MAP_SIZE_M integer", map[string]string{"MAP_SIZE_M": "5000"},
			func(c Config) bool { return c.MapSize == 5000 }},
		{"MAP_SIZE_M decimal", map[string]string{"MAP_SIZE_M": "2500.5"},
			func(c Config) bool { return c.MapSize == 2500.5 }},
		{"SEED", map[string]string{"SEED": "12345"},
			func(c Config) bool { return c.Seed == 12345 && c.HasSeed }},
		{"SEED max uint64", map[string]string{"SEED": "18446744073709551615"},
			func(c Config) bool { return c.Seed == 18446744073709551615 && c.HasSeed }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Load(env(tc.vars))
			if err != nil {
				t.Fatalf("Load(%v): %v", tc.vars, err)
			}
			if !tc.check(got) {
				t.Errorf("Load(%v) = %+v", tc.vars, got)
			}
		})
	}
}

func TestLoadSeedZeroStillCountsAsSet(t *testing.T) {
	got, err := Load(env(map[string]string{"SEED": "0"}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if !got.HasSeed || got.Seed != 0 {
		t.Errorf("SEED=0 gave Seed=%d HasSeed=%v, want 0 and true", got.Seed, got.HasSeed)
	}
}

func TestLoadWithoutSeedLeavesHasSeedFalse(t *testing.T) {
	got, err := Load(env(map[string]string{"TARGET_COUNT": "3"}))
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if got.HasSeed {
		t.Errorf("HasSeed = true with SEED unset")
	}
}

func TestLoadRejectsInvalidValuesNamingTheVariable(t *testing.T) {
	cases := []struct{ name, value string }{
		{"TARGET_COUNT", "abc"},
		{"TARGET_COUNT", "2.5"},
		{"TARGET_COUNT", "0"},
		{"TARGET_COUNT", "-1"},
		{"TARGET_COUNT", "1001"},
		{"TICK_MS", "abc"},
		{"TICK_MS", "0"},
		{"TICK_MS", "-5"},
		{"MAP_SIZE_M", "abc"},
		{"MAP_SIZE_M", "0"},
		{"MAP_SIZE_M", "-100"},
		{"MAP_SIZE_M", "NaN"},
		{"MAP_SIZE_M", "Inf"},
		{"SEED", "abc"},
		{"SEED", "-1"},
		{"SEED", "18446744073709551616"}, // uint64 overflow
	}
	for _, tc := range cases {
		t.Run(tc.name+"="+tc.value, func(t *testing.T) {
			_, err := Load(env(map[string]string{tc.name: tc.value}))
			if err == nil {
				t.Fatalf("Load(%s=%q) returned no error", tc.name, tc.value)
			}
			if !strings.Contains(err.Error(), tc.name) {
				t.Errorf("error %q does not mention %s", err, tc.name)
			}
		})
	}
}

// --- Added after QA review ---

func TestLoadAcceptsTickMsUpTo60000(t *testing.T) {
	got, err := Load(env(map[string]string{"TICK_MS": "60000"}))
	if err != nil {
		t.Fatalf("Load(TICK_MS=60000): %v", err)
	}
	if got.Tick != 60*time.Second {
		t.Errorf("Tick = %v, want 60s", got.Tick)
	}
}

func TestLoadRejectsTickMsAbove60000(t *testing.T) {
	// 9300000000000 ms overflows time.Duration if multiplied unchecked;
	// it must be a clean error, not a panic or a wrapped negative value.
	for _, v := range []string{"60001", "9300000000000"} {
		t.Run(v, func(t *testing.T) {
			_, err := Load(env(map[string]string{"TICK_MS": v}))
			if err == nil {
				t.Fatalf("Load(TICK_MS=%s) returned no error", v)
			}
			if !strings.Contains(err.Error(), "TICK_MS") {
				t.Errorf("error %q does not mention TICK_MS", err)
			}
		})
	}
}

// One tick must never move a target across the whole map: Move assumes a
// single reflection per axis is enough (Speed*dt < size).
func TestLoadRejectsMapSmallerThanOneTickOfTravel(t *testing.T) {
	cases := []struct {
		name string
		vars map[string]string
	}{
		{"MAP_SIZE_M=10, default TICK_MS", map[string]string{"MAP_SIZE_M": "10"}},
		{"MAP_SIZE_M=20 equals MaxSpeed*1s", map[string]string{"MAP_SIZE_M": "20", "TICK_MS": "1000"}},
		{"MAP_SIZE_M=1000, TICK_MS=60000", map[string]string{"MAP_SIZE_M": "1000", "TICK_MS": "60000"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := Load(env(tc.vars))
			if err == nil {
				t.Fatalf("Load(%v) returned no error", tc.vars)
			}
			for _, name := range []string{"MAP_SIZE_M", "TICK_MS"} {
				if !strings.Contains(err.Error(), name) {
					t.Errorf("error %q does not mention %s", err, name)
				}
			}
		})
	}
}

func TestLoadAcceptsMapLargerThanOneTickOfTravel(t *testing.T) {
	vars := map[string]string{"MAP_SIZE_M": "21", "TICK_MS": "1000"}
	got, err := Load(env(vars))
	if err != nil {
		t.Fatalf("Load(%v): %v", vars, err)
	}
	if got.MapSize != 21 {
		t.Errorf("MapSize = %v, want 21", got.MapSize)
	}
}
