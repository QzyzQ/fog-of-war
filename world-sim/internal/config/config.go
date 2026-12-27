// Package config reads world-sim settings from environment variables.
package config

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/QzyzQ/fog-of-war/world-sim/internal/sim"
)

// Config holds world-sim settings.
type Config struct {
	NATSURL     string        // NATS_URL, default "nats://localhost:4222"
	TargetCount int           // TARGET_COUNT, default 8, valid 1..1000
	Tick        time.Duration // TICK_MS, default 1000ms, valid 1..60000
	MapSize     float64       // MAP_SIZE_M, default 10000, must be > 0
	Seed        uint64        // SEED, optional uint64
	HasSeed     bool          // true only if SEED was set
}

// Load reads the config via getenv. An empty string counts as unset.
// Non-numeric or out-of-range values return an error naming the variable.
func Load(getenv func(string) string) (Config, error) {
	cfg := Config{
		NATSURL:     "nats://localhost:4222",
		TargetCount: 8,
		Tick:        1000 * time.Millisecond,
		MapSize:     10000,
	}

	if v := getenv("NATS_URL"); v != "" {
		cfg.NATSURL = v
	}

	if v := getenv("TARGET_COUNT"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 1000 {
			return Config{}, fmt.Errorf("TARGET_COUNT must be an integer from 1 to 1000, got %q", v)
		}
		cfg.TargetCount = n
	}

	if v := getenv("TICK_MS"); v != "" {
		ms, err := strconv.Atoi(v)
		// Range-check before converting: a huge value times time.Millisecond
		// would overflow time.Duration and wrap to a nonsense value.
		if err != nil || ms < 1 || ms > 60000 {
			return Config{}, fmt.Errorf("TICK_MS must be an integer from 1 to 60000, got %q", v)
		}
		cfg.Tick = time.Duration(ms) * time.Millisecond
	}

	if v := getenv("MAP_SIZE_M"); v != "" {
		size, err := strconv.ParseFloat(v, 64)
		// ParseFloat accepts "NaN" and "Inf". NaN fails every comparison,
		// so "size <= 0" alone would let it through (D-025).
		if err != nil || math.IsNaN(size) || math.IsInf(size, 0) || size <= 0 {
			return Config{}, fmt.Errorf("MAP_SIZE_M must be a finite number > 0, got %q", v)
		}
		cfg.MapSize = size
	}

	if v := getenv("SEED"); v != "" {
		seed, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return Config{}, fmt.Errorf("SEED must be an unsigned 64-bit integer, got %q", v)
		}
		cfg.Seed = seed
		cfg.HasSeed = true
	}

	// sim.Move bounces at most once per axis per tick, which only works if
	// one tick of travel is shorter than the map side.
	if maxStep := sim.MaxSpeed * cfg.Tick.Seconds(); maxStep >= cfg.MapSize {
		return Config{}, fmt.Errorf(
			"MAP_SIZE_M (%v) must be larger than one tick of travel at max speed (%v m at TICK_MS=%d)",
			cfg.MapSize, maxStep, cfg.Tick.Milliseconds())
	}

	return cfg, nil
}
