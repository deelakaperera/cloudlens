---
title: "Subnet view shows no subnets"
ticket: ""
source: "TASKS-4-TODAY.md item 3"
status: built
interactive: false
review: "medium"
baseline_revision: "57134c4a02fae1f1863e82cbeeb1f8ac46d2e26e"
---

# Subnet view shows no subnets

## Root cause

`dao.Subnet.List` read the VPC id with `fmt.Sprintf("%v", ctx.Value(internal.VpcId))`. That key is set only when you drill down from the VPC view (`s`). When you open `:subnet` directly, the key is absent, the value becomes the string `"<nil>"`, and `aws.GetSubnets` always sent the filter `vpc-id=<nil>`. EC2 (and LocalStack/moto) returns zero subnets for that filter, so the table stayed empty. The request log of the new stub test shows the bad filter on the old code: `Filter.1.Name=vpc-id Filter.1.Value.1=<nil>`.

A second defect hid behind the first: the VPC drill-down wrote the VPC id into the app-wide context and never removed it. After one drill-down, every later `:subnet` (and a region change while `:subnet` was the root view) stayed filtered to that old VPC. Reproduced in tmux on the pre-fix build: `:subnet` after a drill-down showed only the 2 subnets of the drilled VPC instead of all 8.

## Behavior

- `:subnet` with no VPC context lists every subnet in the region (all pages).
- `s` on a VPC row opens the subnet view filtered to that VPC. Only that view is filtered; a later `:subnet` lists all subnets again.
- The subnet table has a new `VPC-Id` column (2nd column). `Shift-V` sorts by it.
- Subnets with absent optional fields (e.g. an IPv6-only subnet without `CidrBlock`) render an empty cell instead of crashing with a nil-pointer dereference.
- Describe (`Enter`) on a subnet id that EC2 no longer returns shows an empty view instead of panicking on `result.Subnets[0]`.

## Rulings

- Ruling: an absent or empty VPC id means "no filter" in `aws.GetSubnets`. Why: this is the expected behavior from the task. A `vpc-id` filter with an empty value can never match a subnet, so sending it is never useful.
- Ruling: the drill-down scopes the VPC id to the subnet view it opens (set, inject, restore the app context) instead of clearing the key in the `:` command path. Why: `Browser.Init` already captures the context for its own refreshes (`internal/view/browser.go:31`), so restoring the app context keeps the drilled view filtered and cannot leak to other views. The other drill-downs (IAM, ECS, S3) use the same leak-prone pattern, but their child views are only reachable by drill-down, so they are left unchanged.
- Ruling: add a `VPC-Id` column and a `Shift-V` sort to the subnet view. Why: the unfiltered list mixes subnets of all VPCs; without the column the user cannot tell them apart. `Shift-V` is already a sort key in the EBS and disk views, so it introduces no new collision. Cost: the subnet view menu has one more hint (8 → 9).
- Ruling: `GetSubnets` uses the SDK paginator. Why: an account with many subnets must not be cut at one page. On a mid-list error it returns the pages already read and logs the error.
- Ruling: `GetVPCs` (also dereferences `*v.OwnerId`, `*v.CidrBlock`) is not changed. Why: EC2 always returns those fields for a VPC; the task scope is the subnet path.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "subnets do not showing" (`:subnet` with no VPC context lists all subnets) | `internal/dao/subnet.go:29`, `internal/aws/ec2.go:273` | `TestSubnetList/no_vpc_in_context_lists_all`, `/empty_vpc_lists_all` (`internal/dao/subnet_test.go:68`); tmux: `:subnet` on fixed build, moto seeded with 2 VPCs / 8 subnets | test red before fix (`ids = []`, filter `vpc-id=<nil>`), green after; TUI lists all 8 subnets (pre-fix build: empty table) |
| Drill-down from a VPC lists that VPC's subnets | `internal/view/vpc.go:58`, `internal/aws/ec2.go:273` | `TestSubnetList/vpc_drill_down_lists_that_vpc`; tmux: `:vpc`, select `vpc-b7c4…`, `s` | request has `Filter.1.Name=vpc-id`, `Filter.1.Value.1=vpc-a`; TUI shows the 2 subnets of that VPC, crumbs `<vpc> <subnet>` |
| Drill-down filter does not leak to later `:subnet` | `internal/view/vpc.go:62` | `TestVpcShowSubnetsScopesVpcId` (`internal/view/vpc_test.go:20`); tmux: drill-down, Esc ×2, `:subnet` | app context has no VpcId after drill-down, subnet view context has `vpc-a`; TUI lists all 8 (pre-fix build: 2) |
| Nil-pointer derefs on optional fields | `internal/aws/ec2.go:289-296`, `:312` | `TestSubnetList` with an IPv6-only stub subnet (no `cidrBlock`) | empty Cidr Block, no panic; mutation back to `*s.CidrBlock` panics the test |
| VPC-Id column + sort | `internal/render/subnet.go:16`, `:33`; `internal/view/subnet.go:23` | `TestSubnetRender`, `TestNewSubnet` (9 hints); tmux `Shift-V` | column shown; header `VPC-Id↑`, rows grouped by VPC |
| Describe and `/` filter still work on subnets | `internal/view/subnet.go` (unchanged `enterCmd`) | tmux: Enter on a drilled subnet; `:subnet`, `/10.10` | JSON with `"SubnetId": "subnet-4b6d…"`, `"VpcId": "vpc-b7c4…"`; title `SUBNET </10.10> [2/8]` |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; `make build`; gofmt on LF copies of changed files | all packages ok (exit 0); vet exit 0; build ok; gofmt clean; `cloudlens.log` has no panic |
| Test strength | — | mutations: drop `defer app.SetContext(prev)`; restore `*s.CidrBlock`; restore `fmt.Sprintf("%v", …)` | each made a test fail |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not enabled in this WSL distro; manual tmux runs used `moto_server` on :4566 instead |
| golangci-lint | — | NOT VERIFIED | not installed; gofmt and go vet clean |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model; no reviewer target configured), two-pass protocol, on a saved diff of only this task's files (the working tree also holds CRLF noise and other tasks' uncommitted work). All assigned files were checked, plus callers: `browser.go`, `app.go` (inject, PrevCmd, refreshSession), `page_stack.go`, `helpers.go`, `model/table.go`, `model/registry.go`, `ui/keys.go`, `scripts/e2e/smoke.sh`, `scripts/e2e/seed.sh`.
- Verdict: no findings. The reviewer confirmed that the drill-down view keeps its VPC filter on Start, on refresh, and after returning from Describe, because `Browser.Init` captures the context. A region change re-runs the root command with a cleared stack. Shift-V collides only with Ctrl-V (known tcell pitfall), and nothing binds Ctrl-V.
- Note (no action): `scripts/e2e/smoke.sh:66` checks `:subnet` for `Subnet-Id` and `10.42.1.0/24` by substring. The pre-fix code would fail that check, and the fixed code should pass it. Confirming this needs `make e2e-smoke`, which was NOT VERIFIED here.
