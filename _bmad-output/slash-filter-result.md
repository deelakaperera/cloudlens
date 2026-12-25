---
title: "Vim-style '/' filter for loaded resource tables"
ticket: ""
source: "TASKS-4-TODAY.md item 2.1"
status: built
interactive: false
review: "medium"
baseline_revision: "dcce981b952a8046fa25a92b127fa47f7390a48c"
---

# Vim-style '/' filter for loaded resource tables

## Behavior

- Press `/` on any resource table (EC2, S3, SQS, IAM, ECS, GCP views and the rest, i.e. every view built on `view.Table`). A prompt with the 👀 icon opens.
- Typing filters the rows as you type. The query is a case-insensitive regular expression. It is matched against the visible cells of each row. While the query is not yet a valid regex (e.g. `gate(`), it is matched as a literal substring.
- Enter closes the prompt and keeps the filter. The title shows `</query> [matched/total]`.
- Esc in the prompt cancels and clears the filter. Esc on a filtered table clears the filter. Esc on an unfiltered table goes Back, as before.
- `/` again reopens the prompt with the current query. Ctrl-U in the prompt clears the query.
- The filter survives drill-down and return (e.g. describe, then Esc), and refreshes keep it.
- The menu shows `</> Filter`. The Help view does not bind `/` (unchanged).

## Rulings

- Ruling: `/` **filters** rows (k9s convention) rather than jumping between matches with `n`/`N`. Why: cloudlens is k9s-style, and `N` is already "Sort Name" in 14 views. Cost if wrong: a jump mode needs new key bindings on top of this filter state.
- Ruling: CSV export (`z`) names its file from `t.Resource()` rather than by parsing the title. Why: the title now carries the filter. The old parse also panicked in the S3 object view, whose title `s3://bucket` has no spaces. Output names are unchanged for every view that did not panic.
- Ruling: CSV export writes the rows on screen, so a filtered table exports only the matches.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "search them by '/' keystroke" | `internal/view/table.go:103`, `:108` | `TestTableSlashFilterBinding`; tmux run: `/` on EC2 | `/` bound, visible as "Filter"; prompt `👀ᐉ` opens |
| "when results loaded (e.g. all ec2 instances listed)" | `internal/ui/table.go:85`, `:145` | `TestTableFilter` (8 cases); tmux: `DB-` on 5 EC2 rows | title `EC2 </DB-> [2/5]`, only db-primary/db-replica shown |
| "similar to vim": regex, case-insensitive | `internal/ui/table.go:149-151` | `TestTableFilter` case_insensitive / regex_anchor / regex_alternation / invalid_regex; tmux `web\|api`, `gate(` | `[3/5]` for `web\|api`; `gate(` → `[0/5]`, no crash |
| Esc clears filter, then Back | `internal/view/table.go:86` | `TestTableEscClearsActiveFilter`; tmux Esc, Esc | filter cleared; second Esc returns from OBJ to S3 |
| Selection follows filtered rows | `internal/ui/table.go:91`, `:140` | `TestTableFilterSelection`, `TestTableFilterClampsSelection`; tmux Down+Enter on filtered list | describe opened `db-replica` (2nd filtered row) |
| Works across resource views | `internal/view/table.go` (shared base) | tmux `:s3` then `/logs` | `S3 </logs> [2/3]` |
| Drill-down path title kept | `internal/ui/table.go:236`, `:243` | `TestTableFilterKeepsCustomTitle`; tmux in `s3://logs-prod`, `/b` | `s3://logs-prod </b> [1/2]`, back to `s3://logs-prod` after Esc |
| Reopened prompt shows text once | `internal/view/table.go:114` | tmux: `/web` Enter, Esc, `/` | prompt `👀ᐉ` (was `👀ᐉ 👀ᐉ web` before fix) |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; `make build` | all packages ok; 21 view hint counts +1 (new visible `/` hint) |
| Test strength | — | mutations: drop `(?i)`, drop literal fallback, drop clamp, drop custom title | each made a test fail |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not enabled in this WSL distro; manual tmux runs used moto_server on :4566 instead |
| golangci-lint | — | NOT VERIFIED | not installed; gofmt clean, go vet clean |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model), two-pass protocol, all assigned files checked.
- Verdict before fixes: no blocking defects; 3 low findings, all confirmed and fixed:
  1. The reopened filter prompt showed stale text twice (prompt keeps listening while hidden). Reproduced in tmux on the pre-fix build. Fixed at `internal/view/table.go:114`.
  2. Filtering replaced drill-down path titles (`s3://bucket`, `ecs://…`, GCS paths) with ` OBJ `. Reproduced in tmux. Fixed by keeping the custom title in `ui.Table.SetTitle` (`internal/ui/table.go:236`). This also stops sorting from dropping those titles (pre-existing).
  3. `t.Init(nil)` in the new test (staticcheck SA1012). Fixed to `context.Background()`.
- Hardening (reviewer's unverified note on update order): queued filter updates now read the buffer's current text (`internal/view/table.go:135`), so they cannot leave a stale filter if they run out of order.
- Not changed (notes, not defects): `r` "Filter Reset" (`internal/view/browser.go:49`) still only refreshes. Ctrl-U/Ctrl-Q "Clear Filter" act on the `:` buffer, or on the prompt while it is open.

## Follow-ups (not done)

- `.github/workflows/pull-request.yml` pairs `golangci-lint-action@v6` with `version: latest` (v2); the lint step may fail in CI regardless of this change (reviewer observation, not verified).
