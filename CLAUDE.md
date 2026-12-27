# Fog of War — instructions for Claude Code

A sensor-fusion game built as a **learning project**: the owner is using it to get hands-on with Go, Spring Boot, React/TypeScript, test-first development, and pub/sub (later Kubernetes, AWS, Terraform, CI/CD, Prometheus/Grafana). Understanding matters more than speed. Every merged change must be something the owner can explain line by line.

The full spec lives in `notes/` (local only, gitignored — never commit it or quote large parts of it into tracked files). Read it before planning any task.

## Hand-written areas — do NOT write code here

The owner writes these personally. Agents may **review** them after they're written, suggest missing test cases in prose, or give hints when asked, but must not write or rewrite the code or tests, even if asked casually ("just fix it"). If that happens, confirm first.

- Fusion-service correlation logic **and its JUnit tests** (gating, association, tentative tracks, weighted update with sensor reliability, confidence decay, deletion)
- Fusion-service domain class design (Track, Detection, TrackManager, Correlator, SensorRegistry, …). Spring annotations and wiring may be added afterward by agents.
- `sensor-node` detection logic in Go (range check, detection probability, noise, sequence numbers) and its tests
- Phase 2: sensor-side retry and queuing; fusion-side gap and out-of-order handling
- The architecture diagram

Everything else (Compose, Dockerfiles, scaffolding, Spring boilerplate, REST/WebSocket wiring, the React client, later infra) may be generated, but explain anything non-obvious.

## Workflow

The main session acts as **lead**: it holds the spec, writes the brief for each task, dispatches subagents, checks results against the spec, keeps the decision log, and talks to the owner.

For generated work that is more than trivial:

1. **Lead** writes a brief (definition of done, interfaces touched, open decisions). The owner approves it.
2. **`tester`** writes failing tests from the brief before any implementation exists.
3. **`developer`** makes them pass. It may not edit tests; if a test looks wrong it reports back.
4. **`qa`** reviews the diff (read-only) and runs tests and the stack; the developer fixes findings.
5. **Lead** checks against the spec and updates `docs/decisions.md`. The owner reads the diff and merges.

For hand-written areas, only step 4 (QA review) and lead's spec check apply, after the owner has written the code.

Trivial tasks (config tweaks, one-file scaffolding) skip the subagents.

## Decision log — always

`docs/decisions.md` is maintained by Claude. Whenever a decision is made — technology, interface, data shape, process, tooling — add an entry with context, options considered, the decision, and why. Small mid-task decisions count. The owner also adds entries: never rewrite or delete theirs. Mention new entries at the end of each session.

## Git

- One branch per task (`task-N-short-name`); open a PR; the **owner merges**. Never merge yourself.
- Commit tests and the code they cover together.
- Never commit `notes/`, `.env`, or any credential. Use `.env.example` with placeholder values.

## Conventions (from the spec)

- Config comes from environment variables and `config/sensors.yaml`, never hard-coded.
- Go: standard library plus the official NATS client; `go test ./...`.
- Java 21, Spring Boot 3, Gradle (Kotlin DSL) via the wrapper (`./gradlew`).
- Client: React + TypeScript (Vite), SVG map.
- Each service logs one structured JSON line per tick, with timing.
- Keep everything fictional and unclassified: invented sensors, a generic map, no real message formats.
