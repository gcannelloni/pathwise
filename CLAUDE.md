# CLAUDE.md — proxify-hackathon

Proxify Hackathon entry — "Go beyond your stack". Solo. Rules source: https://hackathons.proxify.io/hackathons/agentic-engineering-with-proxify/challenges/learning-paths (scraped 2026-12-03).

## Challenge

Build a service that takes a developer's current skills + a goal (role, project, or new stack) and returns a personal learning path to work through step by step. Built with coding agents, in a stack outside the home stack, in five days.

Organizer example directions:
- Tool that tells you what to skip because you already know it from another language.
- Agent that argues with you about the order of the steps.
- Path that fits the 20 minutes before standup and still works after a missed day.

## Timeline (CET)

| Event | When |
|---|---|
| Kick-off (full brief, starter kit, stack distance) | 4 Dec 2026, 09:00 |
| Submission deadline | 9 Dec 2026, 09:00 |
| Results | 14 Dec 2026, 12:00 |

## Stack

**Go** (home stack Rust → close tier). Fixed; any other language discards the entry. Idiomatic Go is a scored criterion: standard library first, `gofmt`/`go vet` clean, errors returned and wrapped, small interfaces, table-driven tests.

## Code quality (enforced)

- **No `.go` file over 200 lines**, tests included. Split by topic, never by squeezing code.
- `gofmt` clean. Both are checked by `quality_test.go`, so `go test ./...` fails otherwise.
- `make check` (`go vet ./...` + `go test ./...`) must pass before every commit. The pre-commit hook in `.githooks/` and the `check` GitHub Actions workflow run the same command.
- Module path: `github.com/gcannelloni/pathwise`. Remote `origin` is the public fork; push to `main`, never force.
- Commits: signed with SSH, author `Gus <gustavocalonico@gmail.com>`, no AI attribution lines, `Decision: Dn` trailer last when a decision is carried out.

## Session logs

- `go run ./cmd/sessionlog -in ~/.claude/projects/<this project> -out .sessions -redact <words>` rebuilds scrubbed transcripts. Re-run it before submission.
- `.sessions/` is git-ignored on purpose. **Never commit or push it** until the owner has read the transcript and removed the ignore line himself.

## Hard rules

1. Solo, one entry.
2. Coding agents required.
3. Stack: distance (close / medium / far) + eligible stacks are on the Proxify Hackathons app dashboard; table in `STACK_TIERS.md`. **Wrong stack = entry discarded.**
4. First commit after kick-off. Public templates, generators, libraries, plugins, skills allowed. Own earlier code is not, unless a public plugin/skill others already use.
5. **Never keep a secret**: no keys, tokens, `.env` values in repo, logs, or data the service stores.
6. No client code or client data in repo, video, or examples.
7. **Git history stays as is: no squash, rebase, or force-push.**

## Five core capabilities (all must run on screen in the demo)

| Capability | It must |
|---|---|
| Skill profile | Store skills, levels, experience and goal (role, project or new stack) of users. |
| Gap analysis | List skills missing for the goal, starting from the skill graph (`skills.json`). Skills can be added or removed. |
| Learning path | Show the path to achieve the missing skills. |
| Progress check | Tell when a step is done, what comes next, and what happens if the path changes. |
| Agent feature | Show how the LLM/agent changes the experience. |

Scoring: (1) five capabilities working in the video, (2) how idiomatic the code is in the chosen stack, (3) how well the agent feature works, **including when an LLM call fails**. Extensions add no points; tie-break only.

Interface: any (API, CLI, UI). README must name the stack and explain how to run locally.

## Work log — `.worklog/README.md` (enforced via git history)

- Each real decision gets an ID `D1`, `D2`, … in order.
- Log the entry in the same commit as the first code carrying it out, or earlier. Never at the end.
- Every commit carrying out a decision ends with trailer `Decision: Dn` on the **last line** (one line per decision).
- Under 200 lines. No name or personal details in the file. Delete the template example before submitting.
- Fill "Agent's role" honestly: what was asked, where the human steered, corrected or overruled.

## Submission (Proxify Hackathons app, before Wed 9 Dec 09:00 CET)

- Link to own **public** repository.
- README: stack + local run instructions.
- Stack entered in the form.
- Demo video: ≤ 3 min, screen recording only, all five capabilities on screen (YouTube / Vimeo / Loom).
- Decision log (`.worklog/README.md`).
- Agent files as they live in the repo (this file, `.claude/`, hooks) plus session logs. Strip paths, emails, account IDs from logs. No session logs = agentic practice not reviewed.
- Untouched git history.

## Starter kit

Source: https://github.com/proxify-hackathons/go-beyond-your-stack-starter (read-only; this repo is a fork of it). Its README is kept as `docs/challenge.md`. Also here: `skills.json` (100-node skill graph, `id` / `name` / `parent_id`), `STACK_TIERS.md`, `.worklog/README.md`.

## Support

- Slack: `#hackathon-2026`.
- GitHub: Proxify Hackathons org.
