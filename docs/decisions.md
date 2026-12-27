# Decision log

Why things are the way they are. Each entry: context, options considered, decision, reasoning. Newest at the bottom. Entries are written as decisions are made; the owner adds their own too.

---

## D-001 · Agent-based workflow with the main session as lead
*2026-12-26 · Process*

**Context:** I want to use Claude Code to move faster, but the project's purpose is learning, so I can't let the agents become a black box.

**Options:** (a) one Claude session does everything; (b) four subagents (lead, developer, test, QA); (c) the main session acts as lead and dispatches three subagents (tester, developer, qa).

**Decision:** (c). The lead is the main session, not a subagent. Tester, developer, and QA are defined in `.claude/agents/`.

**Why:** Subagents start with no context and can't talk to me directly. The lead has to hold the spec and the conversation with me, so it belongs in the main session. Splitting the other three roles gives each a narrow job and clear limits.

---

## D-002 · The developer agent can't edit tests
*2026-12-26 · Process*

**Context:** If one agent writes both the code and the tests, it tends to write tests that match whatever it built, so the tests stop checking the spec.

**Decision:** The tester writes failing tests from the brief before any implementation exists. The developer must make them pass, and if a test looks wrong it reports back instead of changing it.

**Why:** This keeps the tests independent of the implementation and turns test-first from an intention into a rule. The limit is enforced by instructions, not by tool permissions, so a hook could enforce it later if it slips.

---

## D-003 · Split between hand-written and generated code
*2026-12-26 · Process*

**Context:** Some parts of this project are exactly what interviews test: live coding on data-processing logic, object-oriented design, and system design under unreliable networks.

**Decision:** I hand-write the correlation logic and its tests, the fusion domain class design, the sensor detection logic in Go, the Phase 2 retry and gap handling, and the architecture diagram. Agents generate the scaffolding, Compose and Dockerfiles, Spring boilerplate, the React client, and later the infrastructure. For hand-written parts I write first and the agents only review.

**Why:** I have to be able to make and defend those design calls myself. Generated code is fine where the goal is understanding rather than recall, as long as I can explain it.

---

## D-004 · Full agent loop only for non-trivial tasks
*2026-12-26 · Process*

**Decision:** Small tasks (config tweaks, single-file scaffolding) skip the subagents.

**Why:** Each subagent starts cold and has to re-read context, so four steps for a one-file change cost more than they catch.

---

## D-005 · Gradle (Kotlin DSL) over Maven
*2026-12-26 · Tooling*

**Options:** Maven (XML, very conventional, verbose) or Gradle (Groovy or Kotlin DSL, faster incremental builds, the default in Spring Initializr).

**Decision:** Gradle with the Kotlin DSL, run through the wrapper (`./gradlew`). No system-wide Gradle install.

**Why:** It's the most common choice for new Spring Boot projects, and the Kotlin DSL gives type-checked build files with IDE completion. The wrapper pins the Gradle version in the repo, so a fresh clone builds the same way everywhere.

---

## D-006 · SVG over Canvas for the map
*2026-12-26 · Client*

**Options:** Canvas (immediate mode, scales to thousands of objects) or SVG (DOM elements that are declarative and fit naturally with React).

**Decision:** SVG.

**Why:** With about 10 tracks, 3–5 sensors and a truth overlay, performance doesn't matter. SVG elements can be inspected in browser devtools, styled with CSS, and rendered directly as React components, which makes debugging easier. If Phase 5 adds far more objects, this is worth revisiting.

---

## D-007 · Public monorepo, MIT license
*2026-12-26 · Repo*

**Decision:** One public GitHub repo, `fog-of-war`, under the MIT license.

**Why:** A monorepo keeps later CI and Kubernetes work in one place. Public visibility makes it a portfolio piece, and MIT is the simplest permissive license.

---

## D-008 · Secrets in a gitignored `.env`, with a committed `.env.example`
*2026-12-26 · Repo*

**Decision:** Credentials such as the Postgres password go in `.env`, which git ignores. A committed `.env.example` shows the variable names with placeholder values.

**Why:** The repo is public, and even dev passwords shouldn't be committed. It also keeps to the spec's rule that config comes from the environment.

---

## D-009 · Design spec stays local
*2026-12-26 · Repo*

**Decision:** The spec lives in `notes/`, which git ignores, and never goes into the public repo.

**Why:** It includes personal planning context. The README and this log carry what the public needs to know.

---

## D-010 · Claude maintains this log
*2026-12-26 · Process*

**Context:** I had planned to write this log myself, but writing out every decision would slow me down.

**Decision:** Claude records every decision as it's made, and I add or edit entries when I want to.

**Why:** I still make the calls. Having them written down as they happen gives me a reliable record to review.

---

## D-011 · Toolchain from the distro, NATS CLI via `go install`
*2026-12-26 · Tooling*

**Decision:** Docker, Compose, buildx and JDK 21 come from pacman. The `nats` CLI is installed with `go install` instead of from the AUR.

**Why:** The distro packages get system updates. `go install` builds the CLI from upstream source with the Go toolchain already used for the project, so it skips the extra trust step of an AUR package.

---

## Inherited from the spec (reasoning still to write up)

These choices predate this log. Each needs a proper entry with options and reasoning before it's interview-ready:

- NATS over Kafka (or RabbitMQ) for pub/sub
- Go for the sensor and world-sim services, Java/Spring Boot for fusion
- JSON messages in Phase 1, with a compact binary format planned for Phase 2
- Gate size of 3 × posErr
- k3s over EKS for Kubernetes

---

## D-012 · Commit identity: GitHub handle with the private noreply email
*2026-12-26 · Repo*

**Options:** real name or GitHub handle as the commit author; real email or GitHub's `@users.noreply.github.com` address.

**Decision:** Author `QzyzQ`, email `29738177+QzyzQ@users.noreply.github.com`, set in this repo's git config only. The LICENSE copyright line also uses `QzyzQ`.

**Why:** The noreply address keeps a personal email out of a public history, and GitHub still links every commit to my account. Hiring teams look at the GitHub profile, not raw `git log` author names, so setting my real name on the profile matters more than the commit name.

---

## D-013 · Pin exact image versions
*2026-12-26 · Infra · Task 1*

**Options:** `latest`, a major tag (`nats:2`, `postgres:16`), or an exact version (`nats:2.15.4-alpine`, `postgres:16.16-alpine`).

**Decision:** Exact versions, on Alpine variants.

**Why:** `latest` and major tags can change under you, so a fresh clone next month might pull a different server. Exact tags make the stack reproducible, and upgrades become deliberate one-line changes. Alpine images are smaller and pull faster. A digest pin (`@sha256:…`) would be stricter still, but it isn't worth the friction for a local dev stack.

---

## D-014 · Enable NATS's HTTP monitoring port
*2026-12-26 · Infra · Task 1*

**Decision:** Run NATS with `-m 8222`, which exposes `/healthz`, `/varz` (server stats) and `/connz` (connected clients).

**Why:** It gives the healthcheck something real to probe. It also lets me see which services are connected while debugging, and it's what the Prometheus NATS exporter reads in Phase 3. JetStream (NATS's persistence layer) stays off: Phase 1 is fire-and-forget pub/sub, and Phase 2's loss handling is meant to be built by hand at the edges, not delegated to the broker.

---

## D-015 · Bind published ports to localhost only
*2026-12-26 · Infra · Task 1*

**Options:** `"4222:4222"` (listens on every network interface) or `"127.0.0.1:4222:4222"` (this machine only).

**Decision:** Localhost only, for NATS and Postgres.

**Why:** Docker's port publishing bypasses most host firewalls, so a plain `5432:5432` exposes Postgres to the whole LAN. Containers reach each other by service name (`nats`, `postgres`) on Compose's internal network, which publishing doesn't affect. Host ports exist only so I can use `nats`/`psql` from my own terminal.

---

## D-016 · Fail fast on missing secrets
*2026-12-26 · Infra · Task 1*

**Decision:** The Compose file reads Postgres credentials as `${VAR:?message}`, so `docker compose up` refuses to start without a `.env`, instead of silently using empty values.

**Why:** An empty password either fails in a confusing way or creates an unprotected database. A clear error at startup is better, and it keeps to the spec's "never hard-coded" rule.

---

## D-017 · Healthchecks and restart policy from day one
*2026-12-26 · Infra · Task 1*

**Decision:** Both services get a healthcheck (NATS `/healthz`, Postgres `pg_isready`) and `restart: unless-stopped`.

**Why:** Later services will use `depends_on: condition: service_healthy`, so they won't start before the broker and database are ready. That avoids the classic "fusion-service crashed because Postgres was still initializing" race. The healthchecks also map directly onto Kubernetes readiness probes in Phase 3.

---

## D-018 · Postgres healthcheck over TCP, not the Unix socket
*2026-12-26 · Infra · Task 1 (QA finding)*

**Context:** QA noticed that on a fresh volume, the Postgres image's entrypoint first runs a temporary server, reachable only through its Unix socket, to apply init settings. It then restarts the server for real. A plain `pg_isready` checks the socket, so it can report healthy during that window. A service waiting on `service_healthy` could then connect just as Postgres restarts and fail.

**Decision:** Run the check as `pg_isready -h 127.0.0.1`, over TCP. TCP only opens on the real server.

**Why:** "Healthy" should mean "other containers can connect now". This only bites on first start, which is exactly when a fresh clone gets tested.

---

## D-019 · Changing Postgres credentials requires resetting the volume
*2026-12-26 · Infra · Task 1 (QA finding)*

**Context:** `POSTGRES_USER`, `POSTGRES_PASSWORD` and `POSTGRES_DB` are applied only when the data volume is first initialized. If you edit `.env` later, Postgres keeps the old credentials, and services fail with authentication errors while the healthcheck still passes.

**Decision:** Document it in the README (`docker compose down -v` to reset), and don't add tooling to rotate passwords.

**Why:** The data is disposable simulation output, so wiping the volume is the simplest correct fix. Real credential rotation (`ALTER ROLE` plus a secrets manager) belongs to the AWS phase, if anywhere.

---

## D-020 · Headings use the compass convention (0° = north, clockwise)
*2026-12-26 · Interface · Task 2*

**Context:** The spec never defines what a heading of 0° means. Its own example (a truth target with `heading: 90, speed: 12`, next to a track with `vy: 12`) implies the math convention: 0° = east, counterclockwise.

**Options:** the math convention (`vx = s·cos h`, `vy = s·sin h`, matching the spec's example) or the compass convention (`vx = s·sin h`, `vy = s·cos h`, how navigation and operators read headings).

**Decision:** Compass. 0° = north (+y), 90° = east (+x), angles in degrees in [0, 360). The spec's example values are illustrative only and don't define the convention.

**Why:** The map client is an operator's view, and operators read 090 as east. Using that convention in the interface from the start avoids converting at the UI boundary, where off-by-90° bugs hide. The cost is that the trig is "swapped" from the textbook form, which every service must get right, so tests in each service pin it down.

**Consequence:** Bouncing off a left or right edge maps heading h → 360 − h. Bouncing off a top or bottom edge maps h → 180 − h, normalized into [0, 360).

---

## D-021 · world-sim structure: pure simulation package, thin main
*2026-12-26 · Design · Task 2*

**Decision:** All movement logic lives in `internal/sim`, with no NATS, no clock and no global randomness. The random generator and the time step are passed in. `main.go` only wires config, NATS, the ticker and logging. Config parsing takes a `getenv` function, so tests can supply fake environments.

**Why:** It keeps the logic deterministic and unit-testable without a broker or sleeps. It's the same "functional core, imperative shell" split the correlation code will want. Go's `internal/` directory also stops other modules from importing these packages.

---

## D-022 · Target motion model
*2026-12-26 · Simulation · Task 2*

**Decision:** Fixed speed per target, drawn from 5–20 m/s. Each tick a target turns with probability 0.1, by a uniform ±45°; otherwise it holds its heading. Targets bounce off map edges by mirror reflection.

**Options considered:** a small random heading change every tick (a smooth random walk), or occasional discrete turns.

**Why:** Discrete turns produce straight legs with clear maneuvers. That makes it visible on the map whether fusion's constant-velocity prediction keeps up, and turns are exactly where it should briefly lose a track. A constant random wobble would hide that.

---

## D-023 · Test stubs return zero values instead of panicking
*2026-12-26 · Testing · Task 2*

**Context:** Before implementation, the tester adds stub functions so the tests compile.

**Decision:** Stubs return zero values (`Target{}`, `0`, `Config{}, nil`) instead of calling `panic("not implemented")`.

**Why:** In Go, one panic in a test stops the whole package's test binary, so only the first failing test would report. With zero values every test reports its own failure, which shows the full list of missing behaviors. The cost is that a test can pass by accident when the zero value happens to be correct. Two do here, and both are noted.

---

## D-024 · NormalizeHeading must never return 360
*2026-12-26 · Simulation · Task 2 (found by tester)*

**Context:** The common `math.Mod(h, 360) + 360` approach returns exactly 360.0 for tiny negative inputs like −1e-14, because of floating-point rounding. A turn in Step can produce such a value.

**Decision:** "[0, 360)" is strict. The implementation needs a final guard that maps 360 to 0, and a test pins this down.

**Why:** A heading of exactly 360 would pass most checks but break equality and binning logic downstream. That's the kind of float edge case that only shows up after hours of running.

---

## D-025 · Numeric config must be finite
*2026-12-26 · Config · Task 2 (found by tester)*

**Decision:** `MAP_SIZE_M` rejects `NaN` and `Inf`, which Go's `strconv.ParseFloat` otherwise accepts.

**Why:** A check written as `v <= 0` lets NaN through, because every comparison with NaN is false. Inf would break the simulation silently. Rejecting both at startup fits the fail-fast rule (D-016).

---

## D-026 · Empty lists serialize as `[]`, never `null`
*2026-12-26 · Interface · Task 2*

**Context:** Go's `encoding/json` writes a nil slice as `null`. So a sensor with nothing in range, or a world with no targets, could send `"detections": null` in one message and `"detections": []` in another.

**Decision:** Every list field in every service's messages is always a JSON array, `[]` when empty. Each service's message tests pin this down.

**Why:** Consumers shouldn't have to handle two shapes for "nothing". In TypeScript, `null.forEach` throws. In Java, Jackson would hand the fusion service a null list and invite a NullPointerException. Fixing it at the producer is one line, and it makes the contract unambiguous.

---

## D-027 · A failed publish is folded into the tick's log line
*2026-12-26 · Logging · Task 2 (developer)*

**Context:** The brief asked for exactly one JSON log line per tick, and also for publish errors to be logged at warn level. Following both literally would give two lines on a failed tick.

**Decision:** On a failed publish, the tick line itself is logged at WARN with an `err` field.

**Why:** Phase 3 metrics will count on exactly one line per tick, so that rule wins. The error still isn't lost.

---

## D-028 · Graceful shutdown drains NATS and waits for the drain to finish
*2026-12-26 · Runtime · Task 2 (developer)*

**Decision:** On SIGTERM, `world-sim` stops the ticker and calls `nc.Drain()`. It then waits for the connection's closed event before exiting. A disconnect with a nil error, which is our own close, isn't logged as a warning.

**Why:** `Drain()` returns immediately and flushes in the background, so exiting straight away could lose buffered messages. The NATS client caps the flush at 5 seconds, inside Docker's default 10-second stop grace period. Not logging our own close avoids a false warning on every shutdown.

---

## D-029 · NATS client starts and keeps running without a broker
*2026-12-26 · Runtime · Task 2*

**Decision:** The NATS client is set to retry when the first connection fails, to reconnect forever with a 1-second wait, and to buffer publishes while disconnected.

**Why:** In Compose and later in Kubernetes, startup order isn't guaranteed and the broker can restart. A service that crashes when NATS blips creates restart storms. Buffering means a short outage costs nothing. Phase 2 will add deliberate loss handling on top of this, at the edges, not in the client.

---

## D-030 · Container image: static binary on `scratch`, non-root
*2026-12-26 · Infra · Task 2*

**Options:** `alpine` (about 8 MB, has a shell), `distroless/static` (CA certificates, user database), or `scratch` (empty).

**Decision:** A multi-stage build: compile on `golang:1.27.5-alpine` with `CGO_ENABLED=0`, then copy only the binary into `scratch` and run as UID 65534. The image is about 10 MB.

**Why:** Without C linking the binary needs no libc, so the image contains nothing to patch or exploit beyond our own code. The trade-off is no shell for `docker exec` debugging and no CA certificates. That's fine for plain-TCP NATS, but it would need revisiting for TLS to AWS services in Phase 4.

---

## D-031 · Config cross-checks: tick bounds, and a tick can't cross the map
*2026-12-26 · Config · Task 2 (QA finding)*

**Context:** QA found two ways a valid-looking config broke `world-sim`. A huge `TICK_MS` overflowed `time.Duration` and panicked. A tiny `MAP_SIZE_M` let a target move further than the whole map in one tick, so the single mirror reflection left it outside the map.

**Decision:** `TICK_MS` must be between 1 and 60,000, checked before the conversion to a duration. Startup also rejects any config where `MaxSpeed × tick ≥ MAP_SIZE_M`, with one error naming both variables.

**Why:** Each value is fine on its own; only the combination breaks. Checking the combination at startup is the fail-fast rule (D-016) applied across variables. The alternative, reflecting repeatedly until a target is back inside, would hide a configuration that makes no physical sense.

---

## D-032 · Every tick log line reports connection state and total time
*2026-12-26 · Logging · Task 2 (QA finding)*

**Context:** With NATS down at startup, the logs looked perfectly healthy: publishes were buffered and fast, and nothing said "disconnected".

**Decision:** The tick line gains `connected` (true or false) and `tick_us` (step, marshal and publish together). Startup warns "nats not connected, retrying" if the first connection hasn't succeeded. The seed is logged as a string.

**Why:** A log line should show whether the system is working, not just that the loop ran. `publish_us` only measures copying bytes into the client's buffer, so `tick_us` is the honest cost of a tick. The seed is a 64-bit number, and JavaScript, Grafana and Loki parse large JSON numbers as doubles and round anything above 2^53, so a copied seed would silently replay a different run. A tick while disconnected stays at INFO with `connected:false`, because nothing failed.

---

## D-033 · Shared simulation settings defined once
*2026-12-26 · Config · Task 2 (QA finding)*

**Decision:** `TICK_MS` and `MAP_SIZE_M` live in `.env` and are passed by Compose to every service that needs them, with the same defaults (1000 and 10000). Settings for a single service, like `TARGET_COUNT` and `WORLD_SEED`, sit in their own section of `.env.example`.

**Why:** The sensors, fusion and the client all have to agree with `world-sim` about how big the map is and how often a tick happens. Per-service defaults would drift apart the first time one of them changed.

---

## D-034 · world-sim drops truth messages while NATS is down
*2026-12-26 · Runtime · Task 2 (QA finding, owner decision)*

**Context:** By default the NATS client buffers publishes while disconnected (up to 8 MB, about 2.5 hours of ticks) and sends the whole backlog on reconnect. In QA's test, a 3-second outage delivered 36 old ticks at once. Sensors would treat each one as "now", so fusion would see time jump.

**Options:** (a) disable the buffer and drop ticks while disconnected; (b) keep buffering and have `sensor-node` discard stale truth; (c) keep only the latest message.

**Decision:** (a). The reconnect buffer is disabled (`ReconnectBufSize(-1)`). While disconnected, `world-sim` skips publishing and logs the tick at INFO with `published:false`.

**Why:** Each truth message is a complete snapshot, not a change, so the first message after reconnecting *is* the latest state, and (c) is what (a) already gives. An old snapshot carries no information worth catching up on. This also keeps stale-data handling out of `world-sim` and in the sensor-to-fusion link, where Phase 2 will design it deliberately.

**Owner's note on operator expectations:** in a real COP, the operator wants the last known contact kept on screen with a TTL longer than a few seconds, because a single blip can matter even without follow-up data. That doesn't apply to the truth feed, which no operator sees, but it applies directly to tracks and detections. See the open questions below.

---

## D-035 · The tick loop never waits on the NATS client while disconnected
*2026-12-26 · Runtime · Task 2 (developer finding)*

**Context:** The outage test for D-034 showed the simulation freezing while NATS was down. In nats.go 1.56, each reconnect attempt holds the client's internal lock for up to 2 s while it dials, and both `nc.IsConnected()` and `nc.Publish()` wait on that lock. During a 4.5 s outage the world stepped 3 times instead of about 5, tick lines went missing, and two ticks went out with the same timestamp after reconnect, because Go's `time.Ticker` drops ticks a slow receiver misses.

**Options:** (a) track connection state in an `atomic.Bool` set by the client's connect, disconnect and reconnect callbacks, and check only that flag in the tick loop; (b) move publishing to its own goroutine behind a channel that holds one message, so the tick loop never touches NATS at all.

**Decision:** (a). The tick loop reads the flag and skips NATS entirely while disconnected. The `connected` log field comes from the flag.

**Why:** It's about ten lines and easy to follow. There's still a tiny race: if the connection drops just after the flag is read, one publish can block once. That is acceptable for a simulator. (b) removes even that, at the cost of a goroutine and channel to reason about. The lesson for later services: never call a client library in a loop that must keep time, without knowing what locks it takes.

---

## Open questions (to decide when we get there)

### Q-1 · How long should a track coast, and how does the map show it? (task 5)
The spec starts a single unconfirmed detection as a tentative track at confidence 0.3, lowers confidence every tick without a hit, and deletes the track below 0.1 or after 10 s. With an aggressive decay, a lone blip disappears within a couple of seconds. The owner's COP point argues an operator should keep seeing the last known position of even a single blip for longer, probably faded. To decide: the decay rate per tick, whether tentative and confirmed tracks decay differently, the deletion TTL, and whether the client shows coasting tracks differently from tracks that were just updated. This is part of the owner's hand-written correlation logic.

### Q-2 · Queue every detection, or keep only the latest per sensor? (Phase 2)
Unlike truth, an old detection still carries information: something was there at that time. When the sensor-to-fusion link is lossy or disconnected, should sensors queue every detection message, keep only the latest per sensor, or keep a bounded window? And how should fusion use late detections: apply them at their own timestamp, or discard them past some age? This is part of the owner's hand-written Phase 2 work.
