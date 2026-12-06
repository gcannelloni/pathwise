# Demo video script

Three minutes, screen recording only, all five core capabilities on screen. Times are targets; the advisor's wait is the only part that cannot be rushed.

## Before recording

```sh
rm -f demo.db demo.db-shm demo.db-wal
go build -o pathwise ./cmd/pathwise
./pathwise -db demo.db &                                        # tab A, real advisor
./pathwise -db demo.db -addr 127.0.0.1:8081 -llm-timeout 1ms &  # tab B, advisor that always times out
```

Seed a profile so the recording starts with something to look at:

```sh
api=http://127.0.0.1:8080/api/v1
curl -s -X POST $api/users -d '{"name":"Ada"}'
curl -s -X PUT  $api/users/1/skills/5   -d '{"level":"advanced","years":5}'   # MySQL
curl -s -X PUT  $api/users/1/skills/233 -d '{"level":"advanced","years":6}'   # Git
```

Open <http://127.0.0.1:8080/users/1> in tab A and <http://127.0.0.1:8081/users/1> in tab B. Browser zoom 125 %. Ask the advisor once off camera and reload, so the CLI is warm.

## Shots

| Time | Capability | Do | What the viewer must see |
|---|---|---|---|
| 0:00 | | Terminal: `go run ./cmd/pathwise`, the "listening" log line. Switch to tab A. | It is Go, one command, no key. |
| 0:10 | Skill profile | Add **Docker**, basic, 2 years. Open "not in the list?", add **Rust**, expert, 6 years. | Skills with level and experience are stored; skills outside the graph work. |
| 0:35 | Skill profile | Goal: "Or start from a role" → **Backend developer (Node.js)** → Use role. | Goal kind, title, target level and target skills. |
| 0:50 | Gap analysis | Scroll to Gap. Point at "prerequisite of Nest.js" and the "Already covered" chips. Remove **REST API**. Add **Redis** to the goal. | Missing skills come from the graph; the list can be edited both ways; "Removed by you" can be put back. |
| 1:15 | Learning path | Scroll to Path. Pause on the step boxes, their arrows, hours and "Next up". | Prerequisites first, a clear next step; the stage strip at the top shows the same counts. |
| 1:25 | Agent feature | Click **Ask the advisor what I can skip**. While it runs, keep the pointer on the button text "Asking the advisor…". | The LLM is really called; "advice from claude". |
| 1:45 | Agent feature | Read one suggestion aloud with the pointer (TypeScript: shorten, because of Rust). Click **apply** on it and on one other. | Advice names the skill that carries over; nothing changed until apply; hours drop and the note stays on the step. |
| 2:10 | Progress check | Click **mark done** on the highlighted step. | The box turns green, the next one is highlighted, the progress bar moves, "Next up" changes, the skill appears in the profile at the new level. |
| 2:20 | Progress check | Change the goal's target level to **advanced**, save. Open "What changed". | Steps retargeted and tagged on their boxes, finished step still finished, every change listed. |
| 2:40 | Agent feature, failing | Switch to tab B. Click **Ask the advisor again**. | Banner: "The AI advisor took too long to answer. These suggestions come from the skill graph instead." The Advisor box in the strip turns orange. The page still works. |
| 2:55 | | Terminal: the `WARN advisor failed, falling back` log line. | The failure was real and handled. |

## If something goes wrong

- The advisor takes longer than 20 seconds: keep recording and trim the wait afterwards, or record with `-llm-model haiku` (the default) on a quiet connection.
- Tab B shows real advice: it was started without `-llm-timeout 1ms`.
- A step named after a field of work shows up (DevOps, API): that role was created before day 2; start from a fresh `demo.db`.
