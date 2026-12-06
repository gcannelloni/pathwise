# Work log

Decisions that shaped the solution, logged when they were made. Each commit that carries one out ends with a `Decision: Dn` trailer:

```
git log --grep="Decision: D4" --oneline
git log --oneline -- .worklog/README.md
```

## About your build

| | |
|---|---|
| Stack you built in | Go (close tier from a Rust home stack) |
| Interface (API, CLI, UI, other) | Server-rendered web UI plus a JSON API, one binary |
| Coding agent(s) and model(s) | Claude Code, Claude Fable 5.2 |
| LLM used in the agent feature | Claude (Haiku through `claude -p`) or opencode free models through `opencode run`; skill-graph rules as fallback |
| Extensions built, if any | None yet |

## Decisions

### D1. Server-rendered UI and JSON API from one `net/http` binary

- **When:** day 1
- **Area:** interface
- **Context:** any interface is allowed, but all five capabilities must be visible in a three-minute screen recording, and the code is scored on how idiomatic it is in Go.
- **Options considered:** CLI with subcommands; JSON API demoed with curl; HTTP server with `html/template` pages plus JSON endpoints.
- **Choice:** HTTP server with server-rendered pages and a JSON API on the same service layer.
- **Why:** a page shows profile, gap and path at once, which a terminal cannot do in a short video. `net/http` and `html/template` are the standard library's home ground, so no web framework or JavaScript build is needed. Trade-off: more code than a CLI.
- **Agent's role:** the agent laid out the three options with a recommendation; I picked the recommended one.
- **Commits:** `647cec6`, `8665eb3`
- **Looking back:** to be filled in on day 5

### D2. The agent feature is a skip advisor

- **When:** day 1
- **Area:** agent feature
- **Context:** one capability must show how an LLM changes the experience, and it is scored on how well it works, including when the LLM call fails.
- **Options considered:** skip advisor (the LLM marks steps to skip or shorten because knowledge carries over from skills already held); order debate (a chat that argues about step order); time-boxed sessions (steps cut into 20-minute slots).
- **Choice:** skip advisor. Its output is a suggestion per step that the user applies or ignores.
- **Why:** it has a clear before and after on one screen, and one request with a structured answer is easier to validate and to fall back from than a multi-turn chat. It also matches the hackathon itself: a developer moving to a new stack mostly needs to know what carries over.
- **Agent's role:** the agent proposed the three options from the brief's examples and recommended this one; I agreed.
- **Commits:** `8665eb3`
- **Looking back:** to be filled in on day 5

### D3. Reach the LLM through coding-agent CLIs, not an API key

- **When:** day 1
- **Area:** agent feature, tooling
- **Context:** the service needs an LLM, and the rules forbid any secret in the repo, the logs or the stored data.
- **Options considered:** Claude API through the Go SDK with a key in the environment; OpenAI API the same way; a local model through Ollama; headless coding-agent CLIs (`claude -p` on a Claude subscription, `opencode run` with its free models).
- **Choice:** headless CLIs behind one small interface, with Claude and opencode both supported and selectable by flag.
- **Why:** no key exists anywhere, so none can leak. Two backends prove the interface is real, and anyone can run the demo with opencode at no cost. Trade-off: a process start per request, and the output is free text that the service must parse and validate itself.
- **Agent's role:** the agent recommended the Claude API with a key in an environment variable. I overruled it and asked for subscription-based Claude plus opencode. The agent then checked that both CLIs answer headless and return parseable output before building on them.
- **Commits:** `8665eb3`
- **Looking back:** to be filled in on day 5

### D4. The path is stored and reconciled against a recomputed gap

- **When:** day 1
- **Area:** architecture, data
- **Context:** progress check must say what happens when the path changes. Finishing a step raises the profile level, which removes that skill from the gap, so a path derived only from the gap would lose its own history.
- **Options considered:** recompute the path from the gap on every request and store only completions; store immutable path versions and diff them; store one path per user and reconcile it against the gap after every change.
- **Choice:** store the steps, and after each profile or goal change run a pure function `plan.Reconcile(steps, gap)` that returns the new steps and a list of changes (added, removed, retargeted, reopened).
- **Why:** finished steps stay finished, open steps keep their adjustments, and the change list is exactly what the user needs to see. The function has no I/O, so table-driven tests cover it. Trade-off: steps and gap can disagree if reconciling is ever forgotten, so one service method must own it.
- **Agent's role:** the agent designed this and wrote it with tests; I had not weighed in on it at the time of this commit.
- **Commits:** `3fe4d70`, `647cec6`
- **Looking back:** to be filled in on day 5

### D5. SQLite through `database/sql` with a pure-Go driver

- **When:** day 1
- **Area:** data
- **Context:** profiles, goals and paths of several users must survive a restart, and the README has to get a judge running with as few steps as possible.
- **Options considered:** a JSON file guarded by a mutex; SQLite with the cgo driver `mattn/go-sqlite3`; SQLite with the pure-Go driver `modernc.org/sqlite`; PostgreSQL in Docker.
- **Choice:** SQLite through `database/sql` with `modernc.org/sqlite`, plain SQL, and migrations counted in `PRAGMA user_version`.
- **Why:** `go run` works with no C compiler, no Docker and no server to start. Foreign keys and check constraints guard the data, and replacing a path is one transaction. Plain SQL over an ORM keeps the code close to what the standard library expects. Trade-off: the driver is slower than the cgo one and pulls in the project's only large dependency tree.
- **Agent's role:** the agent chose this and wrote the store and its tests; I had not weighed in on it at the time of this commit.
- **Commits:** `4da83ee`
- **Looking back:** to be filled in on day 5

### D6. A 200-line cap per Go file, enforced by a test

- **When:** day 1
- **Area:** tooling, agent setup
- **Context:** within the first hours the agent had produced a 474-line store file and a 411-line service file. Files that size are hard to review when I do not know the language well, and agents tend to keep appending to whatever file is open.
- **Options considered:** trust review; add `golangci-lint` with a file-length linter; a shell script in a hook; a Go test that walks the repository.
- **Choice:** a hard cap of 200 lines for every `.go` file, tests included, checked together with `gofmt` by `quality_test.go`. `make check`, a pre-commit hook and a GitHub Actions workflow all run `go vet` and `go test`.
- **Why:** a test needs no tool beyond the Go toolchain, so the gate runs the same for me, the agent, the hook and CI. A small cap forces files to be split by topic, which is also how Go packages are usually laid out. Trade-off: more files, and now and then a split that exists only to satisfy the number.
- **Agent's role:** I set the rule and the number after seeing the file sizes. The agent proposed the test-based check over a linter, split the five files that were over the cap, and confirmed the test fails on a 201-line file.
- **Commits:** `bbde2af`
- **Looking back:** to be filled in on day 5

### D7. Treat the LLM answer as untrusted, and always answer the user

- **When:** day 1
- **Area:** agent feature, testing
- **Context:** the agent feature is scored on how it behaves when the LLM call fails. A CLI can be missing, hang, exit with an error, or return prose instead of JSON.
- **Options considered:** show an error and let the user retry; retry until it works; validate the answer and fall back to a deterministic advisor.
- **Choice:** one timeout for the whole request; one retry, only when the answer was unusable; every suggestion checked against the real steps (unknown step, unknown verdict, no reason, hours that do not shorten are dropped); on failure, rules over the skill graph answer instead and the page says which advisor spoke and why. Advice never changes the path until the user applies it.
- **Why:** the user asked a question and should get an answer either way, but must be able to tell a model's judgement from a rule. Not retrying timeouts keeps the wait bounded. Trade-off: the fallback only knows parents, children and siblings, so its advice is thin.
- **Agent's role:** the agent designed the validation and fallback and tested them with a scripted model and fake CLIs. It then ran the real thing three ways: Claude (13 s), opencode (35 s) and a forced 300 ms timeout, which fell back as intended. I had asked for the LLM failure case to be covered; the design is the agent's.
- **Commits:** `8665eb3`
- **Looking back:** to be filled in on day 5

### D8. Only some parents in the skill graph are prerequisites

- **When:** day 2
- **Area:** data, architecture
- **Context:** gap analysis treated every ancestor in the graph as a prerequisite. A review of day 1 showed the DevOps role starting with a step called "DevOps", and Kotlin requiring Android. The graph is a taxonomy: some parents mean "built on" (Node.js for Nest.js), others mean "filed under" (DevOps for Kubernetes), and the data does not say which.
- **Options considered:** leave it and rely on the user removing steps; let the LLM advisor flag wrong prerequisites; add a flag to `skills.json`; keep a hand-made list of the parents that are fields of work.
- **Choice:** a list of twelve "areas" in `internal/skill`, matched by name against the starter graph. `Graph.Prerequisites` returns ancestors minus areas, and gap analysis uses it. An area can still be a target. Parents of custom skills always count as prerequisites.
- **Why:** the path must be right without the LLM, so this could not be the advisor's job. `skills.json` stays byte-for-byte the starter file. Trade-off: the list is my judgement, and a new starter graph would need it checked again; a test fails if a listed name is not in the graph.
- **Agent's role:** the agent found the flaw when I asked it to review its own work and listed it as the most visible one. I told it to fix it. It picked the hand-made list over an LLM check and chose the twelve names; I should review that list.
- **Commits:** `f5858ef`
- **Looking back:** to be filled in on day 5

### D9. Cross-origin protection from the standard library, and atomic completion

- **When:** day 2
- **Area:** security, data
- **Context:** the day 1 review found two gaps. Any website could make a visitor's browser post a form to the local server. And finishing a step wrote the path, the profile level and the reconciled path in three transactions, so a crash in between could leave a step done with the level not raised, which the next reconcile would reopen.
- **Options considered:** for forms: hidden CSRF tokens tied to a cookie; a hand-written `Origin` check; `http.CrossOriginProtection`. For completion: leave it, since reconcile repairs most states; one store method that does all three writes in one transaction.
- **Choice:** wrap the mux in `http.NewCrossOriginProtection()`; compute the finished path in memory and store level, path and history through one `store.CompleteStep` transaction.
- **Why:** the app has no sessions, so tokens would need state that exists for nothing else, while the standard library check uses headers every current browser sends and lets curl through. Completion is the one write where a half-done state loses information. Other changes still save and then reconcile in two transactions; that is safe because reconcile is idempotent. Trade-off: very old browsers without `Sec-Fetch-Site` or `Origin` are not protected.
- **Agent's role:** the agent raised both gaps in its own review and I asked for them to be fixed. It found `CrossOriginProtection` by reading `go doc` rather than writing a check by hand, and proved the rollback with a test that fails the path write on purpose.
- **Commits:** `a972e99`
- **Looking back:** to be filled in on day 5

### D10. Go over Kotlin (logged late)

- **When:** day 1, at kick-off, before any code. Logged on day 2: the agent's review found that the first decision of the project had no entry.
- **Area:** stack
- **Context:** the home stack is Rust and the assigned distance is close, which allows Go or Kotlin.
- **Options considered:** Go; Kotlin.
- **Choice:** Go.
- **Why:** TODO(owner): the agent was told "we have to build this in Go" and was not given the reasons. To be written by me, not by the agent.
- **Agent's role:** none in the choice. After it, the agent installed the Go toolchain, which was not on the machine, and wrote "idiomatic Go" rules into `CLAUDE.md` (standard library first, errors wrapped, small interfaces, table-driven tests).
- **Commits:** every commit from `3fe4d70` on. None carries a `Decision: D10` trailer, because the entry did not exist yet.
- **Looking back:** to be filled in on day 5

### D11. Session logs as scrubbed transcripts, held back until I have read them

- **When:** day 2
- **Area:** agent setup, tooling
- **Context:** the checklist asks for the agent's session logs with paths, emails and account IDs removed. The raw session file is 4.5 MB of JSON and also holds things no rule lists: instruction files from my other projects that the tool injects as context, key names from my machine, and the model's private reasoning.
- **Options considered:** commit the raw file after a search and replace; publish nothing and lose the review of my agent practice; a small Go command that rebuilds a readable transcript from the parts that matter and scrubs it.
- **Choice:** `cmd/sessionlog` writes Markdown: my messages, the agent's answers, its tool calls and the head of each result. Injected context and reasoning are dropped, patterns for paths, emails, IDs, keys and addresses are replaced, and extra words to hide come from a flag so the list is not in the repo. The output directory is git-ignored until I have read it.
- **Why:** an allow-list of what goes in is safer than a block-list on everything, and a transcript is something a judge can read. Publishing is not reversible, so the agent does not get to decide alone that the scrub was good enough. Trade-off: cut tool output loses detail.
- **Agent's role:** I asked the agent to export and scrub the logs into the repo. It built the tool, scanned the result for leftovers, and then did not commit the transcript: it ignored the directory and left the last check to me.
- **Commits:** `dc5ff93`
- **Looking back:** to be filled in on day 5

### D12. The workflow drawn as diagram boxes

- **When:** day 3
- **Area:** interface
- **Context:** the user page was four stacked cards and the path was a numbered list. Nothing showed the whole route from profile to progress at once, and the video has three minutes to show five capabilities.
- **Options considered:** leave the cards; a strip of five stage boxes only; the path as step boxes only; both. For drawing: SVG built in Go, a JavaScript diagram library, or plain HTML boxes with CSS arrows. Copying the diagram from another project of mine was ruled out by the "no earlier code" rule.
- **Choice:** both, as HTML and CSS written here. A strip of five boxes (profile, goal, gap, path, progress) with count badges, and the advisor box hanging off the path on a dashed line, orange when it fell back. The path is a grid of step boxes with arrows; done, next, open and skipped look different, a step added or reopened by a later change carries a tag, and the advisor's suggestion hangs below its step. A small view model in `internal/web/flow.go` decides the states; the templates only draw.
- **Why:** one screen now answers "where am I and what changed", which is what the progress capability asks for. No JavaScript and no new dependency keeps the page server-rendered (D1). Trade-off: CSS lines only work on a fixed grid of four steps per row, so on a narrow screen the boxes stack without lines, and the "added" tag relies on the last twelve history events.
- **Agent's role:** the idea is mine, from a diagram I use elsewhere; I showed the agent a screenshot. It asked whether I meant the stages, the path or both and I picked both. The layout, the box states and the rule for which steps get an "added" tag are the agent's; it checked the result in a browser, including the fallback state. I then asked for a polished version: it drew real connectors (arrows, row turns, a way back from progress to profile), labelled them and gave the advisor its own colour.
- **Commits:** `c53e3c7`, `3c7301e`
- **Looking back:** to be filled in on day 5

## Anything else

To be filled in before submission.
