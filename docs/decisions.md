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
