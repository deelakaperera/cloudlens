---
title: "Show VPC (and subnet) names from the Name tag"
ticket: ""
source: "TASKS-4-TODAY.md item 2"
status: built
interactive: false
review: "medium"
baseline_revision: "57134c4a02fae1f1863e82cbeeb1f8ac46d2e26e"
---

# Show VPC (and subnet) names from the Name tag

## Behavior

- The VPC table (`:vpc`) has a new `Name` column, 2nd after `VPC-Id`. It shows the value of the VPC's `Name` tag. A VPC without a `Name` tag shows an empty cell.
- The subnet table (`:subnet` and the `s` drill-down from a VPC) has the same `Name` column, 2nd after `Subnet-Id` (columns: Subnet-Id, Name, VPC-Id, Owner-Id, Cidr Block, Availability Zone, Subnet-State).
- `Shift-N` sorts both views by `Name` (menu hint `<shift-n> Sort Name`). Unnamed rows sort first ascending, last descending.
- The `/` row filter matches the Name column (it matches every visible cell). Example: `/staging` on `:vpc` shows `VPC </staging> [1/4]`.
- Describe (`Enter`), the `s` drill-down and CSV export still use the id in column 0; the id column did not move.
- `GetVPCs` no longer dereferences optional pointers (`VpcId`, `OwnerId`, `CidrBlock`); it uses `aws.ToString`, so an absent field renders empty instead of panicking.

## Reusable helper

`aws.NameTag(tags []types.Tag) string` in `internal/aws/helpers.go:25` (package `github.com/one2nc/cloudlens/internal/aws`, `types` = `github.com/aws/aws-sdk-go-v2/service/ec2/types`). It returns the value of the `Name` tag, or `""` when the tag is absent or its value is nil. The key match is exact (case-sensitive), as in AWS.

## Rulings

- Ruling: an absent Name tag renders `""` (empty cell), not `-`. Why: the EC2 view already renders a missing Name as empty (`tags["Name"]`), the subnet view renders absent fields as empty, and an empty cell does not match a `/-` filter by accident. Cost if wrong: one-line change in `NameTag` callers or the renderers.
- Ruling: the key match is case-sensitive (`Name` only, not `name`). Why: AWS tag keys are case-sensitive and the console shows only `Name` as the resource name. Cost if wrong: a resource tagged `name` shows no name.
- Ruling: `Shift-N` is the Name sort key in both views. Why: `Shift-N` is already "Sort Name" in EC2, SQS, S3/GCS object views, and the IAM views. Collision check: in tcell v2.13.10 `Ctrl-N` == `'N'`; nothing in the app or these views binds `Ctrl-N` (app-level Ctrl bindings: C, E, Q, R, U, W; views: D, P in object views only). Cost: one more menu hint per view (VPC 9 → 10, subnet 9 → 10).
- Ruling: `scripts/e2e/smoke.sh` now also asserts `cl-e2e-vpc` on `:vpc` and `cl-e2e-subnet` on the subnet drill-down. Why: `seed.sh` already tags both with those names, so the smoke test covers the new column at no extra seeding cost.
- Ruling: `GetInstances` (EC2) keeps its own tag map. Why: the task limits the scope to VPC and subnet; EC2 already shows its name. It is the first candidate to switch to `NameTag` (its `*instance.Tags[key].Value` deref panics on a nil tag value).

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "Show vpc name next to its id" | `internal/aws/ec2.go:245`, `internal/render/vpc.go:16`, `:33` | `TestGetVPCsName` (`internal/aws/ec2_names_test.go`), `TestVpcRender`, `TestVpcRenderNoName` (`internal/render/vpc_test.go`); tmux `:vpc` on moto seeded with 2 named + 2 unnamed VPCs | column order VPC-Id, Name, Owner-Id, …; `prod-core`, `alpha-staging` shown next to their ids, unnamed VPCs empty |
| Name from the `Name` tag, empty if absent | `internal/aws/helpers.go:25` | `TestNameTag` (6 cases: nil tags, no Name, Name among others, lowercase `name`, nil value, nil key) | all pass |
| Reusable helper | `internal/aws/helpers.go:25` | used by `GetVPCs` (`ec2.go:245`) and `GetSubnets` (`ec2.go:293`) | — |
| Subnet Name column | `internal/aws/ec2.go:293`, `internal/render/subnet.go:16`, `:34` | `TestGetSubnetsName`, `TestSubnetRender`; tmux `s` on `alpha-staging`, then `:subnet` | drill-down shows `alpha-private-b`; `:subnet` lists 9 subnets, `prod-public-a` and `alpha-private-b` named, others empty |
| `aws.ToString` in GetVPCs | `internal/aws/ec2.go:244-247` (VpcId, Name, OwnerId, CidrBlock) | `TestGetVPCsName` with a VPC that has no ownerId/cidrBlock/tags | renders empty fields; mutation back to `*v.OwnerId` panics the test |
| `/` filter matches Name | `internal/ui/table.go` (unchanged; matches visible cells) | tmux `:vpc` `/staging`; `:subnet` `/prod-` | `VPC </staging> [1/4]`; `SUBNET </prod-> [1/9]` (only the named prod subnet, not unnamed subnets of the prod VPC) |
| Name sort key | `internal/view/vpc.go:26`, `internal/view/subnet.go:23` | `TestNewVpc`, `TestNewSubnet` (10 hints); tmux `N`, `N` on `:vpc`; `N` on `:subnet` | header `Name↑` then `Name↓`, rows reorder by name |
| Describe and drill-down still use the id | `internal/ui/select_table.go:74` (column 0, unchanged) | tmux `Enter` on drilled subnet | JSON `"SubnetId": "subnet-f17a…"` with tag `"Value": "alpha-private-b"` |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt -l on LF copies of changed files; `make build` | all packages ok (exit 0); vet exit 0; gofmt clean; build ok; `.e2e/cloudlens.log` has no panic |
| Test strength | — | mutations: GetVPCs `Name: ""`; GetSubnets `Name: ""`; `NameTag` matches `"name"`; `*v.OwnerId` | each made a test fail |
| `make e2e-smoke` (LocalStack) | `scripts/e2e/smoke.sh:64`, `:66` | NOT VERIFIED | Docker is not enabled in this WSL distro; manual tmux runs used `moto_server` on :4566 instead |
| golangci-lint | — | NOT VERIFIED | not installed; gofmt and go vet clean |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model; no reviewer target configured), two-pass protocol, on a saved diff of only this task's files (the working tree also holds CRLF noise and other tasks' uncommitted work). All assigned files were checked, plus callers: `dao/vpc.go`, `dao/subnet.go`, `ui/select_table.go`, `ui/table.go`, `ui/table_helper.go`, `ui/keys.go`, `view/table.go`, `view/browser.go`, all `tcell.KeyCtrl*` bindings, `scripts/e2e/smoke.sh`, `seed.sh`, `tui.sh`.
- Verdict: no findings. The reviewer confirmed: the id stays in column 0 (describe, drill-down, marks unaffected); header and field counts match in both renderers; `SortColCmd` looks up columns by name, so the existing Shift-I/S/V sorts still work; Shift-N (== Ctrl-N) and Shift-V (== Ctrl-V) collide with no binding; `NameTag` handles nil tags, keys and values; `seed.sh` already tags the e2e VPC and subnet, so the new `smoke.sh` assertions have data to match.
- Note (pre-existing, not changed): `GetVPCs` is not paginated, and `GetSingleVPC` indexes `result.Vpcs[0]` without a length check (same panic class that the subnet task fixed in `GetSingleSubnet`).

## Other resources that could show a Name tag (not done)

- EC2 instances: already show `Name`, from a private tag map in `GetInstances` (`internal/aws/ec2.go:38-44`) that dereferences `*Key`/`*Value`. Switch to `NameTag`.
- EBS volumes (`EBSResp`) and EC2 snapshots (`Snapshot`): the console shows a Name column from the `Name` tag; cloudlens shows none.
- Security groups: have `GroupName`, but the console also shows the `Name` tag in a separate column.
- AMIs have their own `Name` attribute (already shown); not a tag case.
