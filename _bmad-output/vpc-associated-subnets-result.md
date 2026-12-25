---
title: "VPC describe lists the associated subnets"
ticket: ""
source: "TASKS-4-TODAY.md item 1"
status: built
interactive: false
review: "medium"
baseline_revision: "7447a34"
---

# VPC describe lists the associated subnets

## Behavior

- Enter on a VPC row opens the details page, which now has an **ASSOCIATED SUBNETS (n)** table. The table comes after the IPv4/IPv6 CIDR blocks and before TAGS, and has one row per subnet in the VPC. Columns: Subnet ID, Name (the Name tag), IPv4 CIDR, IPv6 CIDR, AZ, State, Available IPs, Auto public IPv4.
  - The IPv6 CIDR column appears only when at least one subnet has an associated IPv6 block. Blocks in state `disassociating`, `disassociated`, `failing` or `failed` are left out.
  - Rows are sorted by IPv4 CIDR as a number (address, then prefix length), so `10.42.2.0/24` comes before `10.42.10.0/24`. Subnets with no IPv4 CIDR (IPv6-only) come last. Ties are sorted by subnet ID.
  - A VPC with no subnets shows `ASSOCIATED SUBNETS (0)` and `(none)`.
- `j` (raw JSON) shows the VPC fields at the top level, as before. The new key `AssociatedSubnets` follows them and holds the full ec2 `Subnet` objects (all pages, same order as the table). Copy Json (`c`) copies the same document.
- If listing the subnets fails, the VPC describe still works:
  - The JSON gets `AssociatedSubnetsError` with the error text. `AssociatedSubnets` holds the subnets read before the error, or `null` if none were read.
  - The details page shows `ASSOCIATED SUBNETS` with no count, then either `(could not list the subnets: <error>)`, or the partial table followed by `(list incomplete: <error>)`.
- The VPC list has a new **Subnets** column (right-aligned, after Cidr Block) with the number of subnets in each VPC. The cell is empty when the subnets could not be counted, so an unknown count never shows as `0` or as a partial number. CSV export (`z`) includes the column.
- Describe on a VPC that EC2 no longer returns now shows an empty view instead of panicking on `result.Vpcs[0]`.
- `s` (View Subnets) is unchanged.

## Design

- `internal/aws/ec2.go`:
  - `VpcDescription` (`:291`) embeds `types.Vpc`, so the Vpc fields stay at the top level of the JSON. It adds `AssociatedSubnets []types.Subnet` and `AssociatedSubnetsError string` (omitempty).
  - `GetSingleVPC` (`:300`):
    - It calls DescribeVpcs. If the VPC is missing it returns "" (`:310`).
    - It lists the subnets with the `vpc-id` filter, sorts them, and records any error (`:322`).
    - It turns a nil list into `[]` when there was no error, and checks the result of the JSON marshal.
  - `describeSubnets` (`:348`) is the one paginated DescribeSubnets loop. It returns the pages read before an error, together with the error.
  - `GetSubnets` (`:387`) now uses `describeSubnets`. Its behavior does not change: it logs the error and returns the subnets read so far.
  - `vpcIdFilter` (`:337`) builds the `vpc-id` filter. `sortSubnets` (`:364`) sorts with `net/netip`.
  - `GetVPCs` (`:241`) gets counts from `subnetCountsByVpc` (`:275`): one region-wide paginated DescribeSubnets call per list load. There is no call when there are no VPCs.
- `internal/aws/types.go:112`: `VpcResp.Subnets string`. It is empty when the count is unknown.
- `internal/render/vpc.go:19`, `:37`: the Subnets column.
- `internal/render/details/aws.go`: `vpc` calls `writeVpcSubnets` (`:206`). A bare Vpc object (no `AssociatedSubnets` key and no error key) gets no section. The old JSON shape and the old golden test therefore render as before.
- `docs/README.md`: the VPC row in the feature table, and the VPC section (Subnets column, Associated Subnets table, JSON keys, behavior on failure).

## Rulings

- Ruling: the describe document stays a flat Vpc object with two keys added. It is not wrapped as `{"Vpc":…, "Subnets":…}`. Why: the JSON mode, the `/` search over it and the existing `vpc` renderer keep working unchanged, and the old bare-Vpc shape still renders. Cost if wrong: one struct to change.
- Ruling: the JSON holds the full `types.Subnet` objects, not a summary. Why: JSON mode is for the full data, and the details page picks the useful columns. Cost: a VPC with many subnets gives a long JSON document.
- Ruling: rows are sorted by IPv4 CIDR as a number, in the AWS layer, so both modes show the same order and the 5 s describe refresh does not reorder rows. Cost if wrong: one comparator.
- Ruling: a subnet listing error does not fail the describe. It is carried in `AssociatedSubnetsError` and shown on the page. Why: the task requires that the VPC describe never breaks because of the subnets.
- Ruling: add the Subnets count column to the VPC list. Why: it costs one region-wide paginated DescribeSubnets call per list load, not one call per VPC. The table model does not poll (`internal/model/table.go`: the updater is commented out), and the call needs the same IAM permission as the subnet view. Cost: some extra latency on `:vpc` in accounts with many subnets.
- Ruling: no sort key for the Subnets column. Why: it avoids a new key binding and the Shift/Ctrl collision risk.
- Ruling: `GetVPCs` stays unpaginated (DescribeVpcs with no MaxResults returns all VPCs). It is out of scope.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "for vpcs i want to get associated subnets": details page section | `internal/render/details/aws.go:197`, `:206` | `TestRenderVPCAssociatedSubnets` (golden), `TestSDKVPCDescription` (real `aws.VpcDescription` + SDK types); tmux vs moto_server :4588: Enter on `cl-e2e-vpc` | `ASSOCIATED SUBNETS (3)` table: public-a 10.42.1.0/24 us-east-1a, (no name) 10.42.2.0/24 us-east-1c `true`, private-b 10.42.10.0/24 us-east-1b; 251 available IPs each |
| Fetched with DescribeSubnets + vpc-id filter, paginated | `internal/aws/ec2.go:300`, `:348` | `TestGetSingleVPCAssociatedSubnets` (2 pages, filter checked on each request) | both pages requested with `Filter.1.Name=vpc-id`, `Value.1=vpc-a`; 4 subnets returned |
| Ordering by CIDR | `ec2.go:364` | `TestGetSingleVPCAssociatedSubnets` | order `subnet-a (10.0.0.0/20), b (10.0.2.0/24), c (10.0.10.0/24), v6 (no CIDR)` |
| JSON mode (`j`) shows the subnets sensibly | `ec2.go:291` | `TestGetSingleVPCAssociatedSubnets` (VPC fields at top level, full Subnet objects); tmux `j`, `/AssociatedSubnets` | title `vpc-… <json> </AssociatedSubnets> [1/1]`; VPC fields first, then `"AssociatedSubnets": [ {full subnet} … ]` |
| Subnet listing failure does not break the VPC describe | `ec2.go:322`; `aws.go:245` | `TestGetSingleVPCSubnetsFail` (403 on page 1 → `null` + error; 403 on page 2 → partial + error), `TestRenderVPCAssociatedSubnetsCases/listing_failed*`, `TestSDKVPCDescription` | VPC JSON still returned; page shows `(could not list the subnets: …)` / `(list incomplete: …)` |
| VPC with no subnets | `ec2.go:324` | `TestGetSingleVPCNoSubnets`, `…Cases/no_subnets`; tmux Enter on `empty-vpc` | JSON `"AssociatedSubnets": []`; page `ASSOCIATED SUBNETS (0)` / `(none)` |
| IPv6 column only when needed; removed blocks hidden (review F1) | `aws.go:220`, `:238` | `…Cases/ipv6_column_only_when_a_subnet_has_one`, `…Cases/removed_ipv6_blocks_are_left_out`, golden without IPv6 | column present only with an associated block |
| GetSingleVPC unchecked `Vpcs[0]` fixed | `ec2.go:310` | `TestGetSingleVPCNotFound` | returns "", no DescribeSubnets call; mutation removing the check panics the test |
| Subnets count column, no N+1 | `ec2.go:241`, `:275`; `render/vpc.go:19` | `TestGetVPCsSubnetCounts` (3 VPCs, 2 pages: exactly 2 unfiltered requests), `TestGetVPCsSubnetCountsUnknown`, `TestGetVPCsNoVPCsNoSubnetCall`, `TestVpcRender*`; tmux `:vpc` | counts `6` (default VPC), `3`, `0`; unknown → empty cell |
| `s` drill-down and `:subnet` unchanged | `ec2.go:387` | `TestSubnetList` (dao), `TestGetSubnetsName`; tmux `s` on `cl-e2e-vpc`, then `:subnet` | 3 subnets of that VPC; `:subnet` lists all 9 |
| Docs | `docs/README.md:48`, `:141` | `git diff --ignore-cr-at-eol docs/README.md` | VPC row and section updated |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (LF copies of CRLF files); `make build` | all packages ok; vet ok; gofmt clean; build ok (re-run after the review fix) |
| Test strength | — | mutations in `ec2.go`: drop sort; drop `[]` default; drop not-found check; compare CIDRs as text; ignore count error; drop vpc-id filter | each made at least one test fail |
| Runtime log | — | `grep -ci panic .e2e/cloudlens.log` after the tmux run | 0 |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker not available; manual tmux run used moto_server. `smoke.sh` has no VPC-describe assertion. Its `vpc` check strings sit left of the new column and should still match |
| golangci-lint | — | NOT VERIFIED | not installed |

The tmux run happened before the review fix F1 (the IPv6 state filter), which only changes the output for subnets with removed IPv6 blocks. Unit tests cover that case.

## Review

- Level: medium. One fresh independent reviewer (default host subagent on the session model; no reviewer target configured) ran the two-pass protocol on a saved diff of this task's files only.
- `Checked:` covered every assigned file and caller: `ec2.go`, `types.go`, `vpc_subnets_test.go`, `render/vpc.go`, `details/aws.go`, `json.go`, `text.go`, `details.go`, `dao/vpc.go`, `dao/subnet.go`, `view/vpc.go`, `view/helpers.go`, `view/live_view.go`, `model/describe.go`, `ui/table.go`, `view/table.go` (CSV), and `smoke.sh`.
- Verdict: no blocking or medium findings.
- F1 (low, confirmed, fixed): the IPv6 column listed blocks in any state, including removed ones. Fixed at `aws.go:220` and covered by `…Cases/removed_ipv6_blocks_are_left_out`.
- Notes, not changed:
  - API load: with auto-refresh on, the describe view now makes DescribeVpcs + DescribeSubnets every 5 s. This follows the existing 5 s pattern of the describe views.
  - `smoke.sh` has no assertion for the VPC describe page. It was not extended because it cannot be run here.

## Follow-ups (not done)

- `scripts/e2e/smoke.sh` could select `10.42.0.0/16`, press Enter, and check for `ASSOCIATED SUBNETS (1)` and `10.42.1.0/24`. This needs a `make e2e-smoke` run to confirm.
- The open follow-ups in `rendered-details-result.md` still apply:
  - SQS `MaxNumberOfMessages: 100`
  - nil-pointer panics in the EC2/EBS lists
  - tview `…` on tagged titles
