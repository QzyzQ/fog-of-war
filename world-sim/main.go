// Command world-sim owns ground truth: it moves targets every tick and
// publishes their true positions on truth.targets. The movement logic lives
// in internal/sim; this file only wires config, NATS, the ticker and logging.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"math/rand/v2"
	"os"
	"os/signal"
	"strconv"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/QzyzQ/fog-of-war/world-sim/internal/config"
	"github.com/QzyzQ/fog-of-war/world-sim/internal/sim"
)

const subject = "truth.targets"

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	cfg, err := config.Load(os.Getenv)
	if err != nil {
		log.Error("invalid config", "err", err)
		os.Exit(1)
	}

	seed := cfg.Seed
	if !cfg.HasSeed {
		// The top-level rand functions are seeded randomly at program start.
		seed = rand.Uint64()
	}
	rng := rand.New(rand.NewPCG(seed, seed))
	log.Info("starting",
		// Set SEED to this value to replay the same run. Logged as a string
		// because JSON readers like JavaScript lose precision above 2^53.
		"seed", strconv.FormatUint(seed, 10),
		"nats_url", cfg.NATSURL,
		"targets", cfg.TargetCount,
		"tick_ms", cfg.Tick.Milliseconds(),
		"map_size_m", cfg.MapSize,
	)

	// closed is closed by NATS once the connection has fully shut down,
	// so main can wait for Drain to finish before exiting.
	closed := make(chan struct{})
	// connected mirrors the NATS connection state, kept up to date by the
	// connection's event handlers. The tick loop reads this flag instead of
	// calling nc.IsConnected(): that takes the client's lock, which the
	// client holds while redialing (up to 2 s per attempt), so the tick loop
	// would stall for the whole outage (D-035).
	var connected atomic.Bool
	nc, err := connect(cfg.NATSURL, log, closed, &connected)
	if err != nil {
		log.Error("nats connect failed", "err", err)
		os.Exit(1)
	}
	connected.Store(nc.IsConnected()) // fine here: not in the tick loop
	// With RetryOnFailedConnect, Connect returns without error even when the
	// broker is unreachable and keeps trying in the background.
	if !connected.Load() {
		log.Warn("nats not connected, retrying", "url", cfg.NATSURL)
	}

	// ctx is cancelled when the process receives Ctrl-C (SIGINT) or
	// `docker stop` (SIGTERM).
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	run(ctx, cfg, rng, nc, &connected, log)

	err = nc.Drain()
	switch {
	case errors.Is(err, nats.ErrConnectionReconnecting):
		// Nothing to flush: Drain just closes the connection in this case.
		log.Info("nats not connected at shutdown")
	case err != nil:
		log.Warn("nats drain failed", "err", err)
	}
	<-closed
	log.Info("shutdown")
}

// connect dials NATS with options that keep retrying forever, so world-sim
// survives the broker starting late or restarting.
func connect(url string, log *slog.Logger, closed chan struct{}, connected *atomic.Bool) (*nats.Conn, error) {
	return nats.Connect(url,
		nats.Name("world-sim"),
		// Without this, Connect fails immediately if NATS isn't up yet.
		nats.RetryOnFailedConnect(true),
		nats.MaxReconnects(-1), // -1 means never give up
		nats.ReconnectWait(time.Second),
		// -1 disables the reconnect buffer: while disconnected, Publish fails
		// fast instead of queueing. Truth is a snapshot feed, so a stale
		// backlog flushed on reconnect would make sensors see time jump
		// backward and then race forward (D-034).
		nats.ReconnectBufSize(-1),
		nats.ConnectHandler(func(nc *nats.Conn) {
			connected.Store(true)
			log.Info("nats connected", "url", nc.ConnectedUrl())
		}),
		nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			connected.Store(false)
			// err is nil when we closed the connection ourselves (shutdown),
			// which isn't worth a warning.
			if err != nil {
				log.Warn("nats disconnected", "err", err)
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			connected.Store(true)
			log.Info("nats reconnected", "url", nc.ConnectedUrl())
		}),
		nats.ClosedHandler(func(_ *nats.Conn) {
			close(closed)
		}),
	)
}

// run steps the world and publishes it once per tick until ctx is cancelled.
func run(ctx context.Context, cfg config.Config, rng *rand.Rand, nc *nats.Conn, connected *atomic.Bool, log *slog.Logger) {
	world := sim.NewWorld(cfg.TargetCount, cfg.MapSize, rng)
	ticker := time.NewTicker(cfg.Tick)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			tick(world, cfg.Tick.Seconds(), rng, nc, connected, log)
		}
	}
}

// tick advances the world one step, publishes it, and logs one JSON line.
func tick(world *sim.World, dt float64, rng *rand.Rand, nc *nats.Conn, connected *atomic.Bool, log *slog.Logger) {
	tickStart := time.Now()
	world.Step(dt, rng)
	stepTime := time.Since(tickStart)

	// While disconnected, skip the tick's message entirely: nobody would
	// receive it, and the next connected tick carries the current state.
	var payload []byte
	var publishTime time.Duration
	var err error
	published := false
	isConnected := connected.Load()
	if isConnected {
		payload, err = json.Marshal(sim.NewTruthMessage(world, time.Now().UnixMilli()))
		if err != nil {
			// Can't happen for these plain structs, but don't publish garbage.
			log.Error("marshal failed", "tick", world.Tick, "err", err)
			return
		}

		publishStart := time.Now()
		// Publish only hands the bytes to the client's write buffer; it
		// doesn't wait for the server.
		err = nc.Publish(subject, payload)
		publishTime = time.Since(publishStart)
		// The connection can drop between the flag check and Publish. With the
		// reconnect buffer disabled that returns ErrReconnectBufExceeded,
		// which is the same expected drop as above, not a failure.
		if errors.Is(err, nats.ErrReconnectBufExceeded) {
			err = nil
		} else if err == nil {
			published = true
		}
	}
	tickTime := time.Since(tickStart) // step + marshal + publish

	// Exactly one line per tick. A dropped tick (published:false, no err)
	// is expected while disconnected and stays INFO; any other publish
	// error becomes a WARN tick line with an "err" field. The loop keeps going.
	level := slog.LevelInfo
	attrs := []any{
		"tick", world.Tick,
		"targets", len(world.Targets),
		"bytes", len(payload),
		"step_us", stepTime.Microseconds(),
		"publish_us", publishTime.Microseconds(),
		"tick_us", tickTime.Microseconds(),
		"connected", isConnected,
		"published", published,
	}
	if err != nil {
		level = slog.LevelWarn
		attrs = append(attrs, "err", err)
	}
	log.Log(context.Background(), level, "tick", attrs...)
}
