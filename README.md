# Pathwise

Tell it what you know and where you want to be. It works out what is missing, lays out a path, tracks your progress, and asks an LLM which steps you can skip because the knowledge carries over from skills you already have.

Entry for the Proxify hackathon "Go beyond your stack". The challenge brief is in [docs/challenge.md](docs/challenge.md).

**Stack: Go.** Standard library `net/http` and `html/template`, SQLite through `database/sql`. One dependency: the pure-Go driver `modernc.org/sqlite`.

## Run it

You need Go 1.27 or newer. Nothing else: no C compiler, no Docker, no API key.

```sh
git clone https://github.com/gcannelloni/pathwise && cd pathwise
go run ./cmd/pathwise
```

Open <http://127.0.0.1:8080>. Data lives in `pathwise.db` in the current directory; delete the file to start over.

| Flag | Default | Meaning |
|---|---|---|
| `-addr` | `127.0.0.1:8080` | Address to listen on |
| `-db` | `pathwise.db` | SQLite database file |
| `-llm` | `claude` | LLM behind the advisor: `claude`, `opencode` or `none` |
| `-llm-model` | the backend's own | Model name passed to the backend |
| `-llm-timeout` | `1m0s` | How long the advisor waits for the LLM |

### The LLM needs no key

The advisor calls a coding-agent CLI that is already logged in on your machine, so this program never reads or stores a secret.

- `-llm claude` runs [Claude Code](https://claude.com/claude-code) in print mode (`claude -p`) on your Claude login.
- `-llm opencode` runs [opencode](https://opencode.ai) (`opencode run`). With no login it uses opencode's free models. They are slower, so add `-llm-timeout 2m`.
- `-llm none` uses no LLM at all.

If the CLI is missing, slow, or answers with something unusable, the advisor falls back to rules over the skill graph and the page says so. To see that happen, run with `-llm-timeout 1ms`.

## The five core capabilities

| Capability | Where to see it |
|---|---|
| Skill profile | **Profile** and **Goal** sections: skills with level and years, including skills that are not in the graph; a goal that is a role, a project or a stack. Stored per user in SQLite. |
| Gap analysis | **Gap** section: target skills plus their prerequisites in the skill graph, compared with the profile. A parent counts as a prerequisite when the child is built on it (Node.js for Nest.js), not when it is only a field the child is filed under (DevOps for Kubernetes). Add any skill to the goal, remove any from the gap, put it back. |
| Learning path | **Path** section: one step per missing skill, prerequisites first, with levels and estimated hours. |
| Progress check | **Mark done** finishes a step, raises that skill in the profile and names the next step. When the profile or goal changes, the path is reconciled and **What changed** lists every step added, removed, retargeted or reopened. Finished steps stay finished. |
| Agent feature | **Ask the advisor what I can skip**: the LLM reads the profile and the open steps and suggests skip, shorten or keep for each, with the reason and what to focus on. Nothing changes until you press **apply**. |

## JSON API

The pages and the API share one service layer. Every call that changes a user answers with that user's full overview.

```sh
curl -s -X POST localhost:8080/api/v1/users -d '{"name":"Ada"}'
curl -s -X PUT  localhost:8080/api/v1/users/1/skills/92 -d '{"level":"advanced","years":5}'
curl -s -X PUT  localhost:8080/api/v1/users/1/goal -d '{"kind":"stack","title":"Nest backend","level":"intermediate","targets":[163,14]}'
curl -s         localhost:8080/api/v1/users/1
curl -s -X POST localhost:8080/api/v1/users/1/steps/7/complete
curl -s -X POST localhost:8080/api/v1/users/1/advice
curl -s -X POST localhost:8080/api/v1/users/1/advice/14/apply
```

Also: `GET /api/v1/skills`, `GET /api/v1/users`, `DELETE /api/v1/users/{id}/skills/{skill}`, `PUT` and `DELETE /api/v1/users/{id}/gap/excluded/{skill}`.

## Layout

| Path | What it holds |
|---|---|
| `cmd/pathwise` | Flags, wiring, graceful shutdown |
| `cmd/sessionlog` | Turns Claude Code session files into scrubbed Markdown transcripts |
| `internal/skill` | The skill graph and levels |
| `internal/plan` | Pure logic: gap analysis, path reconciliation, progress |
| `internal/store` | SQLite persistence |
| `internal/advisor` | The skip advisor: prompt, validation of the answer, graph fallback |
| `internal/llm` | Claude and opencode CLI backends |
| `internal/service` | Use cases; keeps the stored path in line with the gap |
| `internal/web` | Pages, JSON API, templates, stylesheet |
| `skills.json` | The starter skill graph, embedded in the binary |
| `.worklog/README.md` | Decision log |
| `docs/demo-script.md` | Shot list for the demo video |
| `CLAUDE.md` | Instructions for the coding agent |

## Quality gate

```sh
make check   # go vet ./... && go test ./...
```

`quality_test.go` fails the run if any `.go` file is over 200 lines or is not `gofmt`-formatted. The same command runs in the pre-commit hook (`git config core.hooksPath .githooks`) and in GitHub Actions.

## Limits

- No login: anyone who can reach the server can open every profile. It listens on localhost by default. Cross-site form posts from a browser are rejected.
- Study hours are a fixed estimate per level, not measured.
- The graph fallback only knows parents, children and siblings, so it is much less useful than the LLM.
