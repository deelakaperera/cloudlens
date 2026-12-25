---
title: "Ask for the download location on first object download, then remember it"
source: "Chat request 2026-12-25: 'make it ask for a download location, preferably first time'"
references: []
---

# Ask for the download location on first object download

## Intent & Invariants

Object downloads (S3 and GCS) always went to a fixed folder under the home directory. On the first download, cloudlens now asks where to save files and remembers the answer in its config file. A key lets the user change the folder later.

- INV-1: cloudlens shall not write to stdout or stderr from TUI code; diagnostics go to zerolog.
- INV-2: cloudlens shall keep the other keys in `config.yml` when it saves `downloadDir`.
- INV-3: IF the user cancels the prompt, THEN cloudlens shall not download the object and shall not change the saved folder.

Out of scope: per-object file names, overwrite protection, separate folders per cloud.
Must not change: the Ctrl+D and Ctrl+P bindings, the clipboard copy of the saved path, and the object key that is downloaded.

## Requirements

- REQ-01: WHEN the user presses Ctrl+D on a file and no `downloadDir` is saved, cloudlens shall show a "Download to:" prompt.
- REQ-02: The prompt shall be prefilled with `~/cloudlens/s3objects/` in the S3 view and with `~/cloudlens/gcp_storage_objects/` in the GCS view.
- REQ-03: WHEN the user confirms the prompt, cloudlens shall save the folder as `cloudlens.downloadDir` in `config.yml` and download the object into it.
- REQ-04: WHEN the user presses Ctrl+D and a `downloadDir` is saved, cloudlens shall download into that folder without a prompt.
- REQ-05: WHEN the user presses Shift+D in the S3 or GCS object view, cloudlens shall show the prompt prefilled with the current folder and shall save the confirmed value without downloading.
- REQ-06: WHEN the user presses Esc in the prompt, cloudlens shall close the prompt and change nothing.
- REQ-07: IF the confirmed folder is empty, THEN cloudlens shall keep the prompt open and save nothing.
- REQ-08: cloudlens shall expand a leading `~` to the home directory and shall create the folder if it is missing.
- REQ-09: IF the download fails, THEN cloudlens shall flash an error message that names the cause.
- REQ-10: The GCS download shall write the object's bytes to the file.
- REQ-11: IF the selected row is a folder, THEN Ctrl+D shall do nothing.

## Verification

- Unit tests (`internal/config`): load with a missing file, save into an empty or missing file, save preserving other keys, overwrite an existing `downloadDir`, and expand `~` (INV-2, REQ-03, REQ-04, REQ-08).
- Unit test (`internal/aws`): download an object from a fake S3 endpoint (`httptest`) into a missing nested folder, and check the bytes, path and message; error case (REQ-08, REQ-09).
- Live TUI (tui.sh against a LocalStack-compatible S3 endpoint with a seeded bucket): first Ctrl+D shows the prompt; Esc cancels and nothing is saved; Enter on a custom path saves `config.yml` and the file appears; a second Ctrl+D downloads without a prompt; Shift+D re-prompts and changes the folder (REQ-01..07, REQ-11).
- GCS: compile and unit-level only; no live GCS (NOT VERIFIED live).
