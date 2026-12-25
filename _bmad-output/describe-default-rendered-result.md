---
title: "Rendered details by default in the describe view; j toggles the JSON"
ticket: ""
source: "TASKS-4-TODAY.md item 2"
status: built
interactive: false
review: "medium"
baseline_revision: "f5ee409c7ed835386f7f971f4f6474b6d9476b07"
---

# Rendered details by default in the describe view; j toggles the JSON

## Behavior

- Open a resource (Enter, or `d` on an S3 bucket). The view shows the rendered details (the pages from `rendered-details-result.md`). The title is the resource path with no marker.
- Press `j` (menu: `<j> Toggle Json`) to show the raw JSON. The title becomes `<id> <json>`. Press `j` again to go back to the details.
- `v` is no longer bound. It does nothing in the describe view.
- Details are not wrapped (Left/Right scroll). JSON wraps, as before.
- Each describe view starts in details mode. The mode is not remembered across views.
- Resources with no dedicated renderer get the generic rendering. Text that is not JSON (SQS `<nil>` dump, errors) is shown unchanged. A document with nothing to show (for example the moto S3 bucket describe, where every field is `null`) shows `(no details: press j for the JSON)` instead of `(no details)`.
- The `/` search, `n`/`Shift-N`, the match count, Esc, auto-refresh (`r`), Copy Json (`c`) and the error handling work as before, in both modes. A search that is active stays active across `j`.
- While a prompt is open (`/` search or `:` command), a typed `j` goes to the prompt.

## Design

- `internal/view/live_view.go`:
  - `NewLiveView` sets `details: true` (`:58`). `Init` calls `SetWrap(!v.details)` (`:71`).
  - `display` (`:121`) renders details unless in JSON mode. It replaces `details.NoDetails` with `noDetailsHint` (`:21`).
  - `updateTitle` adds ` <json>` in JSON mode (`:158`), instead of ` <details>` in details mode.
  - `bindKeys`: `ui.KeyJ` → "Toggle Json" (`:205`). The `ui.KeyV` binding is removed.
  - `toggleDetailsCmd` is renamed `toggleJsonCmd` (`:333`). Its logic is unchanged.
- `internal/render/details/details.go:49`: `NoDetails` is exported, so the view can detect an empty page without comparing strings.
- `README.md` key table and `docs/README.md` (EC2, VPC, SG, VM sections) now say that Enter shows the details and `j` switches to the raw JSON.

## Rulings

- Ruling: `j` replaces tview's vim-style `j` (line down) in the describe view. Why: the user asked for `j` explicitly. The view's input capture runs before the TextView's `j` handling (derailed/tview `textview.go:1235`). Down, PgDn and Ctrl-F still scroll, and `k` still scrolls up. Cost if wrong: vim users lose `j` scrolling in describe. To change the key, edit one map key and the docs.
- Ruling: the title marks the non-default mode (` <json>`) and leaves details mode unmarked. Why: the default needs no marker, and the menu says `<j> Toggle Json`. Cost: one string, plus test assertions.
- Ruling: an empty details page shows `(no details: press j for the JSON)`. Why: details is now the default, so a page with no content must still point at the data. The hint is built in the view, which owns the key, and not in the renderer.
- Ruling: menu text is `Toggle Json`, to match the existing `Copy Json`.
- Collision check for `j`:
  - No app-level binding: `App.bindKeys` binds only Ctrl-E, Enter and Tab.
  - No other `KeyJ` binding exists in `internal/`.
  - Lowercase `j` (106) cannot equal a Ctrl key (1–31).
  - Prompt input is routed by `App.keyboard` and by the `InCmdMode` guard in `toggleJsonCmd`.
  - `TestLiveViewSearchKeysFreeAtAppLevel` now checks `KeyJ`.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "make new implemented rendered details section default" | `internal/view/live_view.go:58`, `:71`, `:121` | `TestLiveViewDetailsByDefaultJToggleJson`, `TestLiveViewGenericDetailsByDefault`; tmux: Enter on an SG, a VPC | SG opens on SECURITY GROUP / INBOUND RULES (2) tables; VPC opens on the VPC page; title has no marker |
| "'v' for toggle json (change key to 'j')" | `live_view.go:205`, `:333` | `TestLiveViewSearchBindings` (`j` = "Toggle Json", `v` not bound, 8 hints), `TestLiveViewVIsUnbound`; tmux | menu `<j> Toggle Json`, no `<v>`; `j` → JSON, title `sg-… <json>`; `v` → nothing changes; `j` → details |
| `j` free of collisions; prompt letters go to the prompt | `internal/view/app.go:366` (unchanged); `live_view.go:334` | `TestLiveViewSearchKeysFreeAtAppLevel`, `TestLiveViewToggleJsonIgnoredInPrompt` (through `app.keyboard`); tmux: `/`, type `jvJ` | prompt shows `👀ᐉ jvJ`; mode unchanged; title `</jvJ> [0/0]` |
| Fallback shows something sensible | `live_view.go:121`; `internal/render/details/details.go:49` | `TestLiveViewGenericDetailsByDefault`, `TestLiveViewNoDetailsHintsAtJson`, `TestLiveViewNonJSONShownAsIs`; tmux: `d` on S3 bucket | generic page for EBS; all-null S3 shows `(no details: press j for the JSON)`, `j` shows the JSON |
| `/` search works in both modes | `live_view.go:124` (unchanged search path) | `TestLiveViewSearchInDetailsAndJson`; tmux SG `/tcp`, `n`, `j` | details `</tcp> [2/2]` on the TCP rows; after `j`: `<json> </tcp> [2/2]`, scrolled to the match |
| Refresh keeps the mode | `live_view.go:109` | `TestLiveViewModeSurvivesRefresh`; tmux VPC `j`, `r` | title kept `<json>` after refresh |
| Wrap per mode | `live_view.go:71`, `:338` | `TestLiveViewDetailsNoWrapJsonWraps` (simulation screen) | details row 2 = underline; JSON row 2 continues the wrapped line |
| Error kept on toggle | `live_view.go:339` | `TestLiveViewToggleJsonKeepsError` | error stays; title `<json>`; next load shown as JSON |
| Docs mention the new key | `README.md:125`; `docs/README.md:103`, `:141`, `:149`, `:213` | grep for `Toggle Details`, `<details>` and `v` key mentions | none left in code, docs or scripts |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (LF copy of `live_view.go`); `make build` | all packages ok (exit 0); vet exit 0; gofmt clean; build exit 0 |
| Test strength | — | mutations: default `details: false`; always wrap; no hint; no `<json>` marker; no prompt guard | 11, 1, 1, 4 and 1 failing tests respectively |
| Runtime log | — | `grep -ci panic .e2e/cloudlens.log` after the tmux run | 0 |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available. Manual tmux runs used `moto_server` on :4577. `smoke.sh` has no describe-view assertions |
| golangci-lint | — | NOT VERIFIED | not installed |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model; no reviewer target configured), two-pass protocol, on a saved diff of this task's files only. The `Checked:` list covered every assigned file and caller: `live_view.go`, the tests, `helpers.go` and its 17 callers, `app.go`, `ui/app.go`, `keys.go`, `details/*.go`, tview `textview.go`, the docs and `smoke.sh`. `ui/search.go` was not opened; its path is unchanged.
- Verdict: no defects at or above the bar.
- Notes below the bar, not changed:
  - Long values in details mode are clipped at the right edge with no cue. The no-wrap ruling now applies to every describe view by default. Right/`l` scroll, and `j` gives the wrapped JSON.
  - `j`/`k` are asymmetric (see Rulings).
  - `rendered-details-result.md` described `v`. A one-line pointer to this file was added at its top.

## Follow-ups (not done)

- The follow-ups in `rendered-details-result.md` are still open:
  - SQS describe is always empty (`MaxNumberOfMessages: 100`).
  - nil-pointer panics in the EC2 and EBS lists against moto.
  - tview draws a stray `…` on tagged titles.
