# Shared brief: IAM batch (all four tasks)

Navigation contract, identical for groups, roles and policies:
- `d` on a row (ui.KeyD, visible hint "Details") opens the details (metadata) page in the existing describe LiveView: rendered text by default, `j` toggles JSON. It never requires Enter first.
- Enter: groups keep opening the group's users (unchanged). Roles open a *what it allows* page; policies open the *policy document* page (same LiveView, same `j`). User decision 2026-12-26.
- From the role/policy Enter page, `d` also opens the details (metadata) page. Esc goes back one level each time.
- Existing keys (Shift+P policies, sorts) keep working.
- The Enter page and the `d` page are two describe targets for one resource. Use a second registry key without an alias for the second target; the group task needs only details (registered on `iam:g` itself).
- JSON is the AWS data, with policy documents URL-decoded and embedded as JSON objects, not escaped strings.

Constraints:
- Follow AGENTS.md. Best recent examples: internal/{aws,dao,render,view,render/details}/eks.go and rds_backup.go with their tests.
- aws-sdk-go-v2 only; no other module moves. Paginate every IAM List/Get call (IsTruncated/Marker). Guard nil pointers. Return errors, never print to stdout/stderr.
- Describe path is the row ID. Check that render's row ID is unique and is what the API needs.
- tcell v2.13: Shift+letter == Ctrl+letter. Do not add Shift sort keys whose Ctrl twin is bound at app level; test new keys against app level (see TestEKSKeysFreeAtAppLevel).
- Update README.md / docs/README.md and in-app help where relevant.
- A permission failure on one optional sub-call (e.g. inline policy document) must be shown as such in the page, not silently rendered as "none".

Environment:
- Working tree is CRLF on /mnt/d; ~240 files look modified and are NOT user work. Do not renormalize, stash, checkout, or restore anything. Compare with `git diff --ignore-space-at-eol`.
- Commit ONLY with: /tmp/claude-1000/s/995737397841/scratchpad/commit-lf.sh <message-file> <paths...>. TASKS-4-TODAY.md is staged by the user: never commit or touch it. Do not commit _bmad-output or image deletions. Never push. End messages with: Co-Authored-By: Claude Opus 5.6 <noreply@anthropic.com>
- Tests: AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./... ; go vet ./... ; gofmt on LF copies.
- TUI check: do not use docker/LocalStack. Use LF copies of scripts/e2e/{env,tui}.sh in /tmp/claude-1000/s/995737397841/scratchpad (rewrite ROOT/env.sh source path to the repo) and `uvx --from 'moto[server]' moto_server -p <port>`. Port 4566 is the USER'S OWN LocalStack holding a lab: NEVER send any request to it. Pick a free port (e.g. 4599), point your copied env.sh/tui.sh and every aws CLI call at it explicitly, and require `curl -sf localhost:<port>/moto-api/` to succeed AND your own moto pid to be alive before seeding. ALWAYS source the copied env.sh before any aws CLI call, so real credentials are never used. Stop only processes you started, by pid.
- Temp files go in /tmp/claude-1000/s/995737397841/scratchpad.
