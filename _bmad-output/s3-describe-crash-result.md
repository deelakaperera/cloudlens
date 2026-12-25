---
title: "Fix crash on 'd' (describe) of an S3 bucket"
ticket: ""
source: "TASKS-4-TODAY.md item 2.2"
status: built
interactive: false
review: "medium"
baseline_revision: "dcce981b952a8046fa25a92b127fa47f7390a48c"
---

# Fix crash on 'd' (describe) of an S3 bucket

## Root cause

`d` on a bucket calls `dao.S3.Describe`. That function called two helpers in `internal/aws/s3.go`: `GetBuckEncryption` and `GetBuckLifecycle`. Both helpers discarded the API error and returned the nil output. Then the code dereferenced it:

- `GetBuckEncryption` read `sse.ServerSideEncryptionConfiguration` on a nil `sse` (old `s3.go:118`, where the live panic happened).
- `dao.S3.Describe` read `*be` and `blc.Rules` on nil values.

So describe crashed the whole TUI (`panic: nil pointer dereference`) when any of these was true:

- The bucket has no lifecycle configuration (`NoSuchLifecycleConfiguration`). This is the common case on real AWS.
- The bucket has no default encryption (`ServerSideEncryptionConfigurationNotFoundError`).
- Either call failed for another reason: access denied, the bucket was deleted after listing, or the bucket is in another region (`PermanentRedirect`).

Describe worked only for a bucket in the session region that had both configurations.

## Behavior now

- When a configuration is absent, describe shows `null` for it instead of crashing: `"EncryptionConfiguration": null` and `"LifeCycleRules": null`.
- Describe signs its calls for the bucket's own region, so a bucket outside the session region shows its data. Before the calls, a `HeadBucket` request looks up the region with `manager.GetBucketRegion`. If that lookup fails, describe uses the session region.
- Any other API error, such as `AccessDenied` or `NoSuchBucket`, appears in the standard describe failure view as `get encryption of bucket "x": ...`. The app stays up, and Esc returns to the bucket list.

## Rulings

- Ruling: absent configuration is shown as `null`, not as an error. Why: having no lifecycle or encryption configuration is a normal bucket state, not a failure. Cost if wrong: the view would need a "not configured" label instead of `null`.
- Ruling: a real API error fails the whole describe; it does not show partial data. Why: this is the smallest correct contract, and the error names the call that failed. Cost if wrong: a user who has `s3:GetEncryptionConfiguration` permission but not `s3:GetLifecycleConfiguration` sees an error rather than the encryption half.
- Ruling: `aws.BucketInfo.EncryptionConfiguration` becomes a pointer, so that "absent" marshals as `null` rather than `{"Rules": null}`. Its only user is `dao.merge`.
- Ruling: the region lookup applies only to describe. Enter (browsing objects, `GetInfoAboutBucket`) still uses the session region; see Follow-ups.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "When i click 'd' on a bucket, this crashes. check why" | root cause above; old `internal/aws/s3.go:118`, old `internal/dao/s3.go:48-50` | tmux TUI repro on baseline binary: `:s3`, `d` on `plain-bucket` (moto) | `panic: runtime error: invalid memory address or nil pointer dereference` at `aws.GetBuckEncryption s3.go:118` |
| "implement correct logic": bucket with no encryption, no lifecycle | `internal/aws/s3.go:146-153`, `:162-169` | `TestS3DescribeBucket/no_encryption_no_lifecycle` (red before fix, same panic frame); tmux `d` on `plain-bucket` | PASS; JSON with `"EncryptionConfiguration": null`, `"LifeCycleRules": null` |
| encryption without lifecycle (typical real bucket) | `internal/aws/s3.go:162-169` | `TestS3DescribeBucket/encryption_without_lifecycle` | PASS |
| bucket with both configurations still described | `internal/dao/s3.go:46-58` | `TestS3DescribeBucket/encryption_and_lifecycle`; tmux `d` on `lifecycle-bucket` | PASS; `SSEAlgorithm: AES256`, rule `expire-logs` shown |
| bucket outside the session region | `internal/aws/s3.go:130-143`, `internal/dao/s3.go:46` | `TestS3DescribeBucket/bucket_in_other_region` (red before region fix: 301 PermanentRedirect); tmux `d` on moto `eu-bucket` (eu-west-1) from a us-east-1 session | PASS; rule `eu-rule` shown |
| API errors shown, no crash | `internal/dao/s3.go:47-55` | `TestS3DescribeBucket/encryption_access_denied`, `/lifecycle_access_denied`; tmux `d` on a bucket deleted after listing | PASS; describe view shows `get encryption of bucket "gone-bucket": ... NoSuchBucket`; Esc returns to S3 list |
| region lookup failure falls back | `internal/aws/s3.go:132-135` | `encryption_access_denied` stub answers `HeadBucket` with 403 and no region | PASS (request signed for session region, AccessDenied reported) |
| no regressions | n/a | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test ./...` | exit 0 (aws, dao, render, ui, view ok) |
| static checks | n/a | `go vet ./internal/aws ./internal/dao`; `gofmt -d` on changed files (CR stripped); `go mod verify`; `make build` | all clean |
| LocalStack 3.8.1 / `make e2e-smoke` | n/a | NOT VERIFIED: Docker is not enabled in WSL; moto_server on :4566 was the S3 stand-in | n/a |
| `golangci-lint run ./...` | n/a | NOT VERIFIED: not installed | n/a |

## Changed files

- `internal/aws/s3.go`:
  - `BucketConfig` added.
  - `GetBuckEncryption` and `GetBuckLifecycle` now return `(value, error)` and treat an absent configuration as nil.
- `internal/aws/types.go`: `BucketInfo.EncryptionConfiguration` is now a pointer.
- `internal/dao/s3.go`: `Describe` resolves the bucket region, propagates errors, and `merge` returns the marshal error.
- `internal/dao/s3_test.go` (new): `TestS3DescribeBucket` runs 6 cases against an httptest S3 stub.
- `go.mod`: `github.com/aws/smithy-go` is no longer `// indirect`, because `s3.go` now imports it directly.

## Review

- Executed level: medium. One fresh general-purpose reviewer on the session model, given the scoped diff, the callers, AGENTS.md and the verification log.
- Verdict: no code defects in the first diff.
- Finding accepted and fixed: describe failed for a bucket outside the session region. The SDK does not follow S3 redirects. This is fixed with `BucketConfig`, and the regression test case was red first.
- Finding accepted and fixed: the "lifecycle call fails after encryption succeeds" branch had no test. Added `lifecycle_access_denied`.
- Noted, not acted on: the e2e smoke script (`scripts/e2e/smoke.sh`) has no check for describe on S3; see Follow-ups.
- Coverage gap: LocalStack 3.8.1 behavior is not proven (moto stand-in only).
- The region-lookup follow-up was not sent to a second reviewer; it was verified by tests and a live run only.

## Follow-ups

- Enter on a bucket (`GetInfoAboutBucket`, object browser) still signs requests for the session region, so browsing a bucket in another region likely fails with PermanentRedirect on real AWS. Not reproduced: moto does not enforce region. `aws.BucketConfig` can be reused there.
- `scripts/e2e/smoke.sh` could add `d` on `cl-e2e-logs` and assert the describe JSON, to guard against this crash in CI.
- Unrelated issue found, not fixed: the background describe `updater` (`internal/model/describe.go`) calls `fireResourceFailed` twice and updates the view without `QueueUpdateDraw`. It runs only with auto-refresh (`r`) on.
