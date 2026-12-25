---
title: "Vim-style '/' search inside the describe (JSON) view"
ticket: ""
source: "TASKS-4-TODAY.md item 1"
status: built
interactive: false
review: "medium"
baseline_revision: "57134c4a02fae1f1863e82cbeeb1f8ac46d2e26e"
---

# Vim-style '/' search inside the describe (JSON) view

## Behavior

- Press `/` in the describe view (`Enter` on any resource row). The same prompt as the table filter opens, with the 👀 icon.
- Matches are highlighted as you type. Lines are not dropped. The query is a case-insensitive regular expression. While the query is not a valid regex (e.g. `[x[`), it is matched as a literal substring.
- Every match is drawn black on yellow. The current match is drawn bold black on orange. The view scrolls to the first match.
- `n` goes to the next match and `Shift-N` to the previous one. Both wrap around and scroll the match into view. With no search active, they do nothing.
- The title shows `<path> </query> [i/total]`, e.g. `vpc-ee33… </name> [1/2]`. With no match it shows `[0/0]`.
- Enter closes the prompt and keeps the search. `/` reopens the prompt with the current query. Ctrl-U in the prompt clears the query.
- Esc in the prompt cancels and clears the search. Esc in the view clears an active search first, then goes Back as before.
- Auto-refresh (`r`) keeps the search. The match count updates, the current match index is kept (or falls back to the first match if it no longer exists), and the scroll position does not jump.
- Copy Json (`c`) copies the JSON as described: no color or region tags. A clipboard error is now shown in the flash bar.
- The menu shows `</> Search`, `<n> Next Match`, `<shift-n> Prev Match`.

Bugs fixed on the way (both seen in this view):

- Describe JSON containing tag-shaped text was mangled even with no search. Baseline binary: tag value `[platform] [red::b] [x[] ["id"] name` rendered as `[platform]  [x] [\"id\"] name`. It now renders unchanged.
- Auto-refresh (`r`) blanked the view: the watcher used `context.Background()`, which has no AWS session, so the log showed `Missing Region` and the DAO returned an empty description. The watcher context now derives from the app context (`internal/view/live_view.go:241`).
- Typing a capital `C` in any prompt (`/` search, table `/` filter, `:` command) quit cloudlens. A capital `E` toggled the header, and `U`/`Q` cleared the `:` prompt. Cause: in tcell v2.13.10 the rune `'C'` equals `tcell.KeyCtrlC`, and app-level bindings run before the prompt. Typed runes now go to an open prompt (`internal/view/app.go:369`). Real Ctrl keys still work.

## Extension point for the raw/rendered toggle

- `LiveView.setContent(text string)` (`internal/view/live_view.go:102`) sets the plain text on screen and re-renders it with the active search applied. The search does not know where the text comes from.
- `v.raw` holds the JSON from the model. Copy Json copies `v.raw`, whatever is on screen.
- `ResourceChanged` (`:88`) currently calls `setContent(raw)`. The toggle should store the mode and make `ResourceChanged` call `setContent(raw)` or `setContent(rendered(raw))`. The toggle key handler calls `setContent` the same way. The search, `n`/`N`, the title and Esc then work on the rendered text with no change.
- `ui.TextSearch` (`internal/ui/search.go:55`) is reusable: `SetQuery`, `Markup(text)`, `Next`, `Prev`, `Current`, `Count`. Highlight `ui.SearchRegion` and call `ScrollToHighlight` to bring the current match into view.
- Limit: `Markup` takes plain text and escapes it. If the rendered view needs its own colors, it needs a markup-aware variant (e.g. search the stripped text and map offsets back). Plain box-drawing tables work as is.

## Rulings

- Ruling: `/` **highlights and jumps** (vim `hlsearch` + `n`/`N`) instead of filtering lines as the table filter does. Why: the task asked for it; dropping lines would break the JSON structure. Cost if wrong: swap `Markup` for a line filter.
- Ruling: `Shift-N` (== `tcell.KeyCtrlN`) is Prev Match. Collision check: no app-level binding uses `n`, `N` or Ctrl-N (app bindings: `:`, Ctrl-R/C/U/Q/E, Enter, Tab). Covered by `TestLiveViewSearchKeysFreeAtAppLevel`. A real Ctrl-N also triggers Prev Match; this is the same Shift/Ctrl collision every view already has.
- Ruling: matches never span lines, and empty matches (e.g. `z*`) are skipped. Why: a match per line keeps highlights and scrolling simple. Cost: a query cannot match across a newline.
- Ruling: escape only text that tview would parse as markup (color tags, region tags, `[x[]`-style escapes). `tview.Escape` also escapes plain words like `[office]`, and derailed/tview v0.8.0 drops a character when a line wraps inside such an escape (found in review). Tag-shaped text that wraps exactly inside its escape can still lose a character. That is a tview bug; such text is rare in AWS JSON.
- Ruling: on refresh the current match keeps its index, not its "logical" match. Why: simple and predictable. Cost: if matches are inserted before it, the highlight moves to another match.
- Ruling: the table filter now uses the shared `compileQuery` and `QueryTitle` helpers (`internal/ui/table.go:149`, `:247`), so both features use the same rules and title format. Behavior is unchanged.
- Ruling: the auto-refresh context fix and the prompt-capitals fix are in scope. Why: auto-refresh had to work to verify "highlighting must survive auto-refresh". A query with a capital C quitting the app breaks the feature itself. Both are small and in the input path of this view.
- Ruling: `Describe.Filter` in `internal/model/describe.go` is no longer called. The model was left unchanged to keep the change contained.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "search words inside the json" with `/` | `internal/view/live_view.go:166`, `:293` | `TestLiveViewSearchBindings`; tmux: `/name` in VPC describe | prompt `👀ᐉ name`; title `vpc-ee33… </name> [1/2]` |
| Same look and feel as the table `/` (icon, regex, literal fallback, title) | `internal/ui/search.go:41`, `:50`; `internal/ui/table.go:149`, `:247` | `TestTextSearchCount` (10 cases), `TestQueryTitle`, existing `TestTableFilter`; tmux `\[x\[\]`, `[x[`, `prod\|10\.20` | `[1/1]` on `[x[]`; `[x[` matched literally; alternation `[1/4]` |
| Highlight all matches, current match distinct | `internal/ui/search.go:111` | `TestTextSearchMarkupHighlights` (draws on a tcell simulation screen); tmux capture with colors | others black-on-yellow, current bold black-on-orange |
| Scroll to first match | `internal/view/live_view.go:109`, `:155` | tmux: SG describe, `/vpcid`, where `VpcId` starts below the fold | view scrolls; `"VpcId"` line shown highlighted |
| `n` / `N` next / previous | `internal/view/live_view.go:304`, `:314`; `internal/ui/search.go:93`, `:100` | `TestTextSearchNextPrevWrap`, `TestLiveViewSearch` (3-match wrap), `TestLiveViewNextPrevWithoutSearchPassThrough`; tmux `n`, `n`, `N` | `[1/2]`→`[2/2]`→`[1/2]`→`[2/2]`, highlight moves |
| n/N free of app-level collisions | `internal/view/app.go:374` (unchanged bindings) | `TestLiveViewSearchKeysFreeAtAppLevel` | `KeyShiftN == KeyCtrlN`; neither `n` nor `N` bound at app level |
| Title `</query> [i/total]` | `internal/view/live_view.go:122` | `TestLiveViewSearch` | `sg-0abc [seagreen::b]</WEB> [1/2][aqua::b] ` |
| Esc clears search first, then Back | `internal/view/live_view.go:325` | `TestLiveViewEscClearsSearchThenGoesBack`; tmux Esc, Esc | first Esc: title `vpc-ee33…`, no highlights; second: back to `VPC` table |
| Esc in the prompt cancels | `internal/ui/prompt.go` (unchanged) → `internal/view/live_view.go:148` | tmux: `/owner`, Esc while typing | prompt closed, title without query, no highlights |
| Highlighting survives auto-refresh | `internal/view/live_view.go:88`, `:241`; `internal/ui/search.go:111` (clamp) | `TestLiveViewSearchSurvivesRefresh`, `TestTextSearchKeepsCurrentOnNewText`; tmux: SG `/public`, `n`, `r`, then add a tag with "Public" via aws CLI | `[2/3]` → `[2/4]` after refresh, current match kept; new tag reached with `n` (`[4/4]`) |
| Copy Json copies plain JSON | `internal/view/live_view.go:198` | `TestLiveViewCopyJsonIsPlain`; tmux `c` with search active, then `xclip -o` | flash "Text Copied to Clipboard."; clipboard JSON has 0 tag occurrences, `"[https] public"` intact |
| `[` `]` in JSON not mangled, highlights on the right text | `internal/ui/search.go:27`, `:34`, `:111` | `TestTextSearchMarkupNoQueryIsEscapedText`, `TestTextSearchMarkupHighlights`, `TestTextSearchMarkupRandom` (500 random docs; once run at 30,000 with a bracket-heavy alphabet), `TestTextSearchMarkupWrapped` (widths 5–70); tmux VPC and SG describe at 200 and 35 columns | text unchanged on screen; baseline binary showed `[platform]  [x]` |
| Query containing `[` or a regex | `internal/ui/search.go:41` | tmux `\[x\[\]`, `[x[`, `name\|\[x\[`, `\[https\]\|cidrip`, `CidrIp\|Egress` | `[1/1]`, `[1/1]`, `[1/3]`, `[1/4]`, `[1/4]` |
| Capital letters in a prompt | `internal/view/app.go:369` | `TestAppKeyboardLetsPromptTypeCapitals`; tmux `/CidrIp\|Egress`; table `/PROD-Core`; Ctrl-E outside the prompt | no exit (before: `__CLOUDLENS_EXITED__` on `C`); `[1/4]`; `VPC </PROD-Core> [1/2]`; header toggles |
| Search not hard-wired to one content string | `internal/view/live_view.go:102`; `internal/ui/search.go:55` | — | see "Extension point" |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt on new files and LF copies of edited files; `make build` | all packages ok (exit 0); vet exit 0; gofmt clean; build exit 0 |
| Test strength | — | mutations: no escaping; no-query unescaped; current tag = match tag; keep empty matches; no clamp; drop `(?i)`; Esc always Back; no `Highlight`; no title; `N` calls Next; app guard removed; `escapeText` = identity | each made a test fail |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not enabled in this WSL distro; manual tmux runs used `moto_server` on :4566 instead. `smoke.sh` has no describe-view assertions |
| golangci-lint | — | NOT VERIFIED | not installed; gofmt and go vet clean |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model; no reviewer target configured), two-pass protocol, on a saved diff of only this task's files. All assigned files and callers were checked (`helpers.go`, `describe.go`, `prompt.go`, `cmd_buff.go`, `ui/app.go`, `keys.go`, `action.go`, `view/table.go`, all DAO `Describe` implementers, tview `util.go`/`textview.go`, tcell `key.go`). `page_stack.go` was not opened in full; this diff does not change it.
- Finding (medium, confirmed, fixed): `tview.Escape` escaped every `[word]`, and derailed/tview v0.8.0 drops a character when a wrapped line breaks inside an escape (`[office]` rendered as `[o|fice[]` at width 30). Reproduced with the new `TestTextSearchMarkupWrapped` (failed before the fix). Fixed by escaping only tag-shaped text (`internal/ui/search.go:27-36`). The test passes, and the no-wrap property test passes at 30,000 iterations.
- Note, not changed: after a describe failure (cow error message), starting a search re-renders the last good content over the error. Minor; the content is the last data loaded.
- Note for the follow-up task: `ResourceChanged` always calls `setContent(raw)`; the toggle must route refreshes through the mode on screen (see "Extension point").
- Reviewer confirmed: inserted tags cannot combine with neighbouring raw text (20,000-document fuzz); real Ctrl keys arrive as `KeyCtrl*`, not `KeyRune`, so Ctrl-C still quits; threading is safe (all state on the UI goroutine); `table.go` helper extraction is behaviour-identical; CRLF is kept on edited files and new files are LF.

## Follow-ups (not done)

- tview `GetRegionText` panics on lines that end with a color tag (index out of range in derailed/tview v0.8.0 `textview.go:603`). cloudlens does not call it; tests avoid it.
- The prompt prints the query without escaping, so a query like `[red::]` changes the prompt's color while typing (existing, also in the table filter).
- `liveViewTitleFmt` in `live_view.go` stays unused (existing).
