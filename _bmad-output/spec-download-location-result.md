---
title: "Ask for the download location on first object download"
ticket: ""
source: "_bmad-output/spec-download-location.md"
status: built
interactive: true
review: "medium"
baseline_revision: "dcce981b952a8046fa25a92b127fa47f7390a48c"
---

# Ask for the download location on first object download

## Behavior now

- The first download (the key shown as `<shift-d> Download Object`; Ctrl+D is the same key) opens a "Download to:" dialog. The dialog is prefilled with `~/cloudlens/s3objects/` (S3) or `~/cloudlens/gcp_storage_objects/` (GCS).
- Enter or OK saves the folder as `cloudlens.downloadDir` in `config.yml` (in `$CLOUDLENSCONFIG`, default `~/.config/cloudlens/`) and downloads into it. Esc or Cancel closes the dialog and changes nothing. An empty value keeps the dialog open with a hint.
- Later downloads go straight to the saved folder, including after a restart. To change the folder, edit or delete `downloadDir` in `config.yml`.
- A leading `~` expands to the home directory. Missing folders are created.
- A failed download flashes the error and leaves no partial file.
- If `config.yml` cannot be read, the dialog is shown. If it cannot be written, the download still runs and a warning says that the folder was not remembered. A broken `config.yml` is not overwritten.
- GCS downloads now write the object's bytes. Before, they wrote the Go struct text of the reader (`&{16 0 {...`).
- The clipboard copy moved from `aws`/`gcp.DownloadObject` to the view, so unit tests no longer overwrite the developer's clipboard.

## Spec change

REQ-05 (a separate Shift+D "change folder" key) was dropped by the user. It cannot be done as specified: with tcell v2.13.10 (in `go.mod` at HEAD), `tcell.KeyCtrlD` is 68, which is the same code as `ui.KeyShiftD` (`'D'`). Every Shift+letter binding collides with Ctrl+letter (see Follow-ups).

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| INV-1 | `internal/view/download.go:17-62`, `internal/aws/s3.go:80`, `internal/gcp/storage.go:124` (zerolog and flash only) | `grep` for fmt.Print/os.Stdout in changed files; live tmux run | No stdout writes; screen intact |
| INV-2 | `internal/config/download.go:48` | `TestSaveDownloadDirKeepsOtherKeys` | Pass; other keys and nested `active.region` kept |
| INV-3 | `internal/ui/dialog/input.go:14`, `internal/view/download.go:32` | Live: Esc in dialog | Dialog closed; no `config.yml`; no file |
| REQ-01 | `internal/view/download.go:17` | Live: first Shift+D on `top.txt` | Dialog "Download to:" shown |
| REQ-02 | `internal/config/download.go:16-18`, `buck_obj.go:81`, `storage_bucket_obj.go:85` | Live (S3) | Prefilled `~/cloudlens/s3objects/`; GCS prefill NOT VERIFIED live |
| REQ-03 | `internal/view/download.go:32-46`, `internal/config/download.go:48` | Live: confirm custom folder; `TestSaveDownloadDirCreatesFile` | `config.yml` has `downloadDir`; file downloaded |
| REQ-04 | `internal/view/download.go:17-26` | Live: Ctrl+D and Shift+D afterwards, and after restart | Downloaded without dialog |
| REQ-05 | — | — | Dropped by user (see Spec change) |
| REQ-06 | `internal/ui/dialog/input.go:14` | Live: Esc | Nothing saved or downloaded |
| REQ-07 | `internal/view/download.go:35-38` | Live: Ctrl+U, Enter | Dialog stays; flash "Enter a download folder, or press Esc to cancel" |
| REQ-08 | `internal/config/download.go:90`, `s3.go:80-88`, `storage.go:124-132` | `TestExpandHome`, `TestDownloadObjectExpandsHome`, `TestDownloadObjectWritesIntoMissingFolder`, `TestDownloadObjectWritesObjectBytes`; live folder with a space | Pass; nested folders created |
| REQ-09 | `internal/view/download.go:51-55`, `s3.go` error path | `TestDownloadObjectMissingKeyLeavesNoFile`; live: object deleted, then download | Flash `download top.txt: ... StatusCode: 404`; no file left |
| REQ-10 | `internal/gcp/storage.go:152` | `TestDownloadObjectWritesObjectBytes` (fake endpoint via `STORAGE_EMULATOR_HOST`); fails on the old `fmt.Fprint` code | Pass; file bytes match. Live GCS NOT VERIFIED |
| REQ-11 | `buck_obj.go:80`, `storage_bucket_obj.go:84` (file-type guard kept) | Live: Shift+D on folder `docs` | No dialog, no download |
| Save fails | `internal/view/download.go:39-44` | Live: `CLOUDLENSCONFIG` read-only | File downloaded; warning "was not remembered: permission denied" |
| Load fails | `internal/view/download.go:18-20` | Live: broken `config.yml` | Dialog shown; download done; file not overwritten |

Commands: `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test ./...` (exit 0, all packages ok), `go vet ./...` (ok), gofmt on changed files (clean), `make build` (ok). Live: LF copies of `scripts/e2e/{env,tui}.sh` with `moto_server -p 4566` instead of LocalStack, because Docker is not available in this WSL.

NOT VERIFIED: `golangci-lint` (not installed), `make e2e-smoke` (needs Docker/LocalStack), live GCS download.

## Rulings

- Ruling: one `downloadDir` setting for S3 and GCS - smallest change, matches the spec's out-of-scope list - cost if wrong: add a per-cloud key.
- Ruling: the folder is saved as typed (for example `~/dl`), not expanded - keeps the config portable - cost if wrong: none at runtime; expansion happens on each download.
- Ruling: if saving fails, the download still runs and the warning replaces the success message - the user still gets the file and learns why the dialog will come back - cost if wrong: the success flash text is not seen in that rare case.
- Ruling: `DownloadObject` returns `(path, size, error)` and the view formats the message and copies to the clipboard - keeps cloud packages free of UI side effects and tests off the clipboard - cost if wrong: none; there are only two callers.
- Ruling: the GCS `fmt.Fprint` bug is fixed in this change - the function was being rewritten and REQ-10 covers it - cost if wrong: none.

## Review

- Level: medium; one fresh reviewer (default subagent, session model) on the saved diff. Verdict: no blocking defects. Coverage: all assigned files and callers checked.
- Fixed: (1) a config load or save failure blocked all downloads; (2) unit tests wrote to the developer's clipboard. Also added the GCS byte test for the "cannot verify" item.
- Not acted on: (1) relative folder paths resolve against the start directory - only `~` expansion is specified; (2) GCS downloads use the shared folder after an S3 save - by spec; (3) downloads use the session region rather than the bucket region - unchanged and out of scope.

## Follow-ups

- Key collision (not fixed): with tcell v2.13.10, each Shift+letter binding has the same key code as Ctrl+letter. For example, Shift+P and Ctrl+P both open "Pre-Signed URL", and the help shows Ctrl+D as `<shift-d>`. A view that binds both Shift+X and Ctrl+X fails to compile ("duplicate key"); where only one is bound, both key presses trigger it.
