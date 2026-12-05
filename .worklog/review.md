# Owner review of agent-made decisions

Several decisions in the work log were made by the coding agent without the owner weighing in, and the log says so. This file is the agent's hand-over for that review: what each decision claims, where to look, and the question only the owner can answer. When a decision has been reviewed, its "Agent's role" line in `README.md` gets updated with what the owner changed or confirmed, and its row here is ticked.

| Done | Decision | Look at | Question for the owner |
|---|---|---|---|
| [ ] | D4 stored path, reconciled against the gap | `internal/plan/reconcile.go`, `internal/plan/reconcile_test.go` | Finishing a step raises the profile level, and raising the goal later reopens the step and drops its "done" mark from the path. Is that what you want a learner to see? |
| [ ] | D5 SQLite with a pure-Go driver | `internal/store/schema.go`, `go.mod` | The driver is the only dependency and brings a large indirect tree. Is zero setup for the judge worth that, or would a JSON file have been enough? |
| [ ] | D7 untrusted LLM answer, graph fallback | `internal/advisor/parse.go`, `fallback.go`, `graph.go` | The fallback only knows parents, children and siblings. Is thin advice with a clear label better than an honest "advisor unavailable, try again"? |
| [ ] | D8 twelve areas that are not prerequisites | `internal/skill/areas.go` | Read the twelve names. Is any of them something a learner should study first (API before REST API? Android before Kotlin?), and is any field missing? |
| [ ] | D9 cross-origin protection, atomic completion | `internal/web/server.go`, `internal/store/paths.go` | Other writes still save and reconcile in two transactions. Accept that, or make every change atomic? |
| [ ] | D10 Go over Kotlin | `.worklog/README.md` | Write the "Why" yourself. The agent does not know it. |

Not decisions, but claims to check before submitting:

- The hours per level in `internal/plan/step.go` (6, 12, 20, 30) are invented.
- The role templates in `internal/service/templates.go` are the agent's guess at what each role needs.
- Every "Looking back" field in the work log is still a placeholder.
