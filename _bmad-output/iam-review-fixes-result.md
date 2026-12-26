---
title: "IAM review fixes: user lists and the Shift+P hint"
source: "_bmad-output/iam-batch-shared.md"
status: built
interactive: false
review: "none"
baseline_revision: "ced44b9"
---
# IAM review fixes

Commit: `c43ab6307281a967c44f5f04a3bf5ab225afda48` (feature/search, not pushed).

| Fix | Code | Evidence |
|---|---|---|
| User lists read every page, return errors, accept nil fields, print nothing | `GetUsers`, `GetGroupUsers` in `internal/aws/iam.go` | `TestGetUsers`, `TestGetGroupUsers`, seen failing first (nil panic, missing error, one page). TUI: user129 of 130 is listed (page size 100) |
| DAOs return the error, and `errNoAWSSession` without a session | `internal/dao/iam_user.go`, `iam_group_user.go` | `TestIAMUserListsFail`, seen failing first. TUI with a 403: "Listing iam:u failed: ... AccessDenied" and "Listing Group Users failed: ... AccessDenied" |
| Shift+P hint "Managed Policies" | `internal/view/iam_user.go`, `iam_role.go`, `iam_user_group.go` | `TestNewIamUser`, `TestNewIamRole`, `TestNewIamUserGroup`. TUI: hint in the header of all three, and the key opens the list from users and groups |

- Creation time format is unchanged (UTC; the old code also resolved to UTC).
- Docs: no change. They already say "managed policies" and never named the hint "View".
- Row IDs: both user renderers set every row ID to "" (unchanged). Nothing in these views reads the ID: Shift+P takes the name column. A future describe on users needs the user name as row ID.

Checks: `go test -count=1 ./...` and `go vet ./...` pass; gofmt clean on LF copies. TUI against own moto (4611) through a proxy (4612): Enter, `d`, `j` and Esc in `:iam:g`, `:iam:r`, `:iam:p`, as each view binds them.

## Not verified

- Real AWS and LocalStack.
- More than one page of group users in the TUI (moto was seeded with two members); the stub test covers it.
- Shift+P from `:iam:r` was not pressed in this run; only its hint was checked. Its handler is unchanged.

## Other findings, not fixed

- Group views flash "userName: <group>" on Enter and Shift+P (`internal/view/iam_user_group.go`); it should say group.
- `config.GetLocalTimeZone` prints to stdout on failure (`internal/config/helpers.go`); other lists still call it.
