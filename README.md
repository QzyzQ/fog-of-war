# Fog of War

A sensor-fusion game. Simulated sensors report noisy, partial detections of hidden targets over a pub/sub bus, and a fusion service correlates them into tracks: each player's picture of the battlefield. All sensors, maps and message formats are invented.

**Status:** Phase 1 in progress: a playable single-player local version in Docker Compose.

## Architecture

*Diagram coming in task 9.*

| Component | Tech | Role |
| --- | --- | --- |
| `world-sim` | Go | Moves targets and publishes ground truth |
| `sensor-node` (×3) | Go | Detects targets in range, with noise and misses |
| NATS | NATS 2.15 | Pub/sub bus between services |
| `fusion-service` | Java 21, Spring Boot 3 | Correlates detections into tracks and serves them over REST/WebSocket |
| PostgreSQL | PostgreSQL 16 | Tracks and detection history |
| `client` | React + TypeScript (Vite) | SVG map of fused tracks, with a ground-truth debug overlay |

## Conventions every service follows

- **Map:** a square, `MAP_SIZE_M` meters on a side (default 10 km), x/y in meters, origin at the bottom left.
- **Headings:** compass degrees in [0, 360): 0 = north (+y), 90 = east (+x), clockwise. So `vx = speed·sin(h)` and `vy = speed·cos(h)`.
- **Time:** Unix milliseconds. One tick every `TICK_MS` (default 1000).
- **Messages:** JSON over NATS. Empty lists are always `[]`, never `null`.

| NATS subject | Publisher | Payload |
| --- | --- | --- |
| `truth.targets` | world-sim | `{"tick":7,"ts":1798349332893,"targets":[{"id":"T1","x":4915.4,"y":5514.1,"heading":278.5,"speed":19.6}]}` |

Ground truth is published only while NATS is connected. Ticks during an outage are dropped, not queued.

## Running locally

Requires Docker with the Compose plugin.

```sh
cp .env.example .env   # then set a real POSTGRES_PASSWORD
docker compose up
```

So far this starts NATS (client port 4222, monitoring at http://127.0.0.1:8222), PostgreSQL (port 5432), and `world-sim`. All ports bind to 127.0.0.1 only. To watch the targets move:

```sh
nats sub truth.targets          # NATS CLI: go install github.com/nats-io/natscli/nats@latest
docker compose logs -f world-sim
```

`world-sim` logs its random seed at startup. Set `WORLD_SEED` in `.env` to that value to replay the same run.

Postgres reads the credentials in `.env` only when its data volume is first created. After changing them, reset the database with `docker compose down -v` (this deletes its data).

## Repo layout

```
world-sim/        Go module: moves targets, publishes ground truth
sensor-node/      Go module (task 3)
fusion-service/   Spring Boot, Gradle (tasks 4–6)
client/           React + TypeScript, Vite (task 7)
config/           sensors.yaml (task 3)
docs/             decision log
```

## Why things are built this way

See [docs/decisions.md](docs/decisions.md).

## License

MIT
