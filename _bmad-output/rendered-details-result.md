---
title: "Rendered details toggle in the describe view"
ticket: ""
source: "TASKS-4-TODAY.md item 4"
status: built
interactive: false
review: "medium"
baseline_revision: "57134c4a02fae1f1863e82cbeeb1f8ac46d2e26e"
---

# Rendered details toggle in the describe view

> Superseded in part by [describe-default-rendered-result.md](describe-default-rendered-result.md): details is now the default mode and `j` (not `v`) toggles the raw JSON.

## Behavior

- Open a resource (Enter, or `d` on an S3 bucket). The view shows the raw JSON, as before.
- Press `v` (menu: `<v> Toggle Details`) to show the rendered details. The title becomes `<id> <details>`. Press `v` again to go back to the JSON.
- The details are plain text: section headings with an underline, aligned key/value blocks, and box-drawn tables. Fields with no value (null, `""`, `[]`, `{}`) are left out.
- In details mode, lines are not wrapped, so tables stay aligned in a narrow terminal. Left and Right scroll horizontally. JSON mode still wraps.
- The `/` search, `n`/`Shift-N`, the match count in the title, and Esc all work on the details text. A search that is active stays active when you toggle, and its matches are counted again on the text now shown.
- Auto-refresh (`r`) keeps the mode: each refresh is rendered in the mode on screen. The search and current match index are kept, as before.
- Copy Json (`c`) copies the raw JSON in both modes.
- Each describe view starts in JSON mode. The mode is not remembered across views.
- After a describe error (the cow message), `v` changes the mode and the title but keeps the error on screen. The next successful load is shown in the new mode.
- Text that is not JSON (for example, the SQS describe output, which is a Go `%v` dump) is shown unchanged in details mode.

What is rendered per resource:

| Resource (describe JSON) | Details page |
|---|---|
| Security group (`DescribeSecurityGroupsOutput`) | **SECURITY GROUP**: Group ID, Group name, Name tag, Description, VPC ID, Owner ID. **INBOUND RULES (n)**: Protocol, Port range, Source, Description. **OUTBOUND RULES (n)**: Protocol, Port range, Destination, Description. **TAGS (n)**. Each IpPermission gives one row per IPv4 range, IPv6 range, prefix list and security group pair. Protocol `-1` shows as `All`; tcp/udp/icmp/icmpv6 (and 6/17/1/58) show as TCP/UDP/ICMP/ICMPv6; other protocol numbers stay numbers. Ports: no ports or `-1` → `All`; From = To → `443`; otherwise `1024-65535`. ICMP: `All`, `Echo request (8)`, `Destination unreachable (3) code 4`, `Type 42`. SG peers show as `sg-1 (name)`; a peer in another account shows as `222/sg-1`; a VPC peering connection appends ` via pcx-…`. A permission with no peer shows `-`. |
| VPC (`Vpc`) | **VPC**: ID, Name, State, IPv4 CIDR, Default VPC, Tenancy, DHCP options, Owner ID. **IPV4 CIDR BLOCKS** table. **IPV6 CIDR BLOCKS** table (only when there are any). **TAGS**. |
| Subnet (`Subnet`) | **SUBNET**: ID, Name, State, VPC ID, IPv4 CIDR, Available IPs, Availability zone (with AZ ID), Default for AZ, Auto-assign public IPv4, Auto-assign IPv6, Owner ID, ARN. **IPV6 CIDR BLOCKS** table (only when there are any). **TAGS**. |
| EC2 (`DescribeInstancesOutput`) | One page per instance. **EC2 INSTANCE**: ID, Name, State, State reason, Instance type, Launch time, Availability zone, private/public IPv4 and DNS, VPC ID, Subnet ID, AMI ID, Platform, Architecture, Key pair, IAM profile, Monitoring, Root device. **SECURITY GROUPS**, **NETWORK INTERFACES** (ID, Subnet, Private IP, Public IP, Security groups, Status) and **BLOCK DEVICES** (Device, Volume ID, Status, Delete on termination, Attach time) tables. **TAGS**. |
| Every other resource (EBS, snapshots, images, ECS, S3 bucket describe, GCP views) | Generic rendering. Scalar fields come first as a key/value block, in JSON order. Scalar lists are joined with `, ` (one per line when long). Nested objects become indented sections. Arrays of flat objects with up to 8 columns become tables; other arrays get one `Key[i]` section per element. AWS tag lists become a `Tags (n)` Key/Value table sorted by key. Nesting deeper than 12 levels is shown as compact JSON. A document with nothing to show gives `(no details)`. |

A dedicated renderer that does not recognise the document (for example `{"SecurityGroups": []}`) passes it to the generic rendering. A renderer panic is recovered and logged, and the raw JSON is shown instead.

## Design

- `internal/render/details` (new): `Render(resource, raw string) string` (`details.go:29`). The renderer registry is keyed by resource name (`details.go:20`: `sg`, `vpc`, `subnet`, `ec2`); lookup also tries the lowercase name, so the `SG` alias works. The JSON is decoded with key order kept (`json.go:31`). Tolerant accessors (`at`, `strAt`, `obj`, `arr`) let the renderers walk any shape without checks at each step. Output is built by `page` (`text.go`): headings, aligned fields, box tables, width from go-runewidth (the library tview uses). `nameTag` (`json.go:240`) is the JSON counterpart of `aws.NameTag`.
- `internal/view/helpers.go:23`: `describeResource` passes the resource name to the view (`v.resource`). This is the only place a describe `LiveView` is created.
- `internal/view/live_view.go`:
  - `update` (`:103`) is the body of `ResourceChanged` and runs on refresh. It calls `setContent(v.display(raw))`.
  - `display` (`:115`) returns the raw JSON or `details.Render`.
  - `toggleDetailsCmd` (`:322`) flips the mode and the wrap, then re-renders. It does nothing while a prompt is open (`v` is text there).
  - The title gets ` <details>` (`:148`). `failed` (`:88`) keeps a describe error on screen.
- `go.mod`: `github.com/mattn/go-runewidth` moved from indirect to direct (same version, v0.0.27), because the new package imports it. This matches what `go mod tidy` produces for that line.

## Rulings

- Ruling: the key is `v` ("view"). Why: free in the describe view (c, r, f, /, n, Shift-N, Esc are taken) and at app level (`:`, Ctrl-R/C/U/Q/E, Enter, Tab). Lowercase runes cannot collide with Ctrl keys (1–31) in tcell v2.13.10. Covered by `TestLiveViewSearchKeysFreeAtAppLevel`. Cost if wrong: change one map key.
- Ruling: the details are plain text, not colored. Why: the `/` search escapes and highlights plain text. Coloring would need a tag-aware search. Cost: headings and tables have no color.
- Ruling: details mode does not wrap lines; Left/Right scroll. Why: wrapped box tables break apart in a narrow terminal. tview `ScrollToHighlight` also scrolls horizontally to a match. Cost: long cells need horizontal scrolling.
- Ruling: the title marker has no color tags (` <details>`). Why: derailed/tview v0.8.0 compares the title's byte length (tags included) with the printed width and draws a stray `…` at the right edge of any tagged title. The same artifact appears with the existing search title.
- Ruling: dedicated pages show the important fields only, not every JSON field. Why: the task asked for "important information nicely"; the full JSON is one key away and Copy Json copies all of it. Cost: `/` in details mode cannot find fields the page leaves out.
- Ruling: TCP/UDP `0-65535` is shown as `0-65535`, not `All`, as the AWS console does. Only protocol `-1`, missing ports, or `-1` ports give `All`.
- Ruling: tags are sorted by key (byte order, so `Name` sorts before lowercase keys). AWS returns them in no fixed order.
- Ruling: empty values are left out of key/value blocks and generic sections. Why: AWS JSON has many nulls. Rule tables keep empty Description cells, so the columns stay aligned.
- Ruling: the mode is per view and starts as JSON. Why: JSON is the default, as the orchestrator ruled. Cost: a user who prefers details presses `v` once per resource.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "Add a separate button when i enter the json mode" | `internal/view/live_view.go:195`, `:322` | `TestLiveViewSearchBindings` (8 hints, `v` visible as "Toggle Details"); tmux: menu after Enter on an SG | `<v> Toggle Details` in the menu |
| JSON stays the default; toggle back returns to JSON | `live_view.go:115`, `:322` | `TestLiveViewToggleDetails`; tmux: SG `v`, `v` | JSON → details → JSON; title `sg-… <details>` → `sg-…` |
| "security groups … Ingress and Egress permissions nicely listed on a table" | `internal/render/details/aws.go:13`, `:60`, `:138` | `TestRenderSecurityGroup` (full golden: IPv4, IPv6, prefix list, same/cross-account SG, ICMP, range, all traffic), `TestPortRange` (12 cases), `TestProtocol`, `TestRenderSecurityGroupPeering`, `…PeerWithoutEntries`, `…WithoutRules`, `TestSDKSecurityGroup` (real `ec2.DescribeSecurityGroupsOutput` marshalled); tmux on moto SG with 5 ingress permissions + 1 egress | INBOUND RULES (6) table: TCP 443 0.0.0.0/0 https; TCP 443 ::/0 https6; TCP 22; TCP 8000-8080 sg-…(from-lb); ICMP Echo request (8); All All sg-self. OUTBOUND RULES (3) incl. UDP 53. TAGS (2) |
| VPC, subnet, EC2 pages | `aws.go:170`, `:200`, `:227` | `TestRenderVPC` (golden), `TestRenderSubnet`, `TestRenderEC2`, `TestSDKVPCAndSubnet`, `TestSDKInstance` (real SDK types); tmux on moto VPC (with IPv6 block), subnet, EC2 instance | pages as in the table above; EC2 shows SECURITY GROUPS, NETWORK INTERFACES, BLOCK DEVICES, TAGS |
| "render important information nicely" for every other resource | `internal/render/details/generic.go:21` | `TestRenderGeneric` (golden: fields, flat-array table, tags, nested sections, non-flat array), `TestRenderGenericTables`, `TestRenderGenericValues` (11 cases), `TestRenderGenericKeepsDocumentOrder`; tmux EBS volume in us-west-2, S3 bucket describe | EBS: field block + `Tags (2)` table; S3 all-null document → `(no details)` |
| Never panic on odd JSON; non-JSON text shown as is | `details.go:29`, `:50`; `json.go:31`; `generic.go:25` | `TestRenderNotJSON` (10 inputs incl. error text, `&{…}`, trailing data, truncated JSON, invalid UTF-8), `TestRenderDeepNesting` (500 levels), `TestRenderRandomJSON` (3,000 random documents × 5 renderers, no recover), `FuzzRender` run 45 s (1.27 M execs, 0 failures); tmux SQS describe | non-JSON returned unchanged; no control characters in output; SQS `<nil>` unchanged in details mode |
| Title indicates the mode | `live_view.go:148` | `TestLiveViewToggleDetails`, `TestLiveViewSearchInDetails`; tmux | `sg-0f4e… <details> </https> [1/2]` |
| `/` search works in rendered mode | `live_view.go:322` (re-renders through `setContent`) | `TestLiveViewSearchInDetails`; tmux SG `/tcp\|udp`, `n`×4 | `[1/5]` → `[5/5]`; current match bold on orange, others on yellow |
| Copy Json copies raw JSON in either mode | `live_view.go` `copyJson` (unchanged, copies `v.raw`) | `TestLiveViewToggleDetails`; tmux `c` in details mode, then `xclip -o` parsed with Python `json.load` | "Text Copied to Clipboard."; clipboard is valid JSON with all ingress permissions |
| Auto-refresh keeps the mode | `live_view.go:103` | `TestLiveViewDetailsSurviveRefresh`; tmux: `r`, then an ingress rule added with the aws CLI (twice, on two builds) | new rule row appeared in the details table (`UDP 5000-5100 pl-…`, `TCP 8443 192.168.0.0/16 https-alt`); title kept `<details>` and the search (`[5/6]`, `[1/2]`) |
| Tables stay aligned in a narrow terminal | `live_view.go:322` (`SetWrap(!details)`) | `TestLiveViewDetailsNoWrap` (simulation screen); tmux at 70 columns, then Right ×30 | rows clipped, not wrapped; Right scrolls to the long description |
| `v` inside a prompt is text | `live_view.go:322` (`InCmdMode` guard) | `TestLiveViewToggleDetailsIgnoredInPrompt`; tmux `/` then `vpn` | prompt shows `…vpn`, mode unchanged |
| Describe error stays visible on toggle (review F1) | `live_view.go:88`, `:103`, `:322` | `TestLiveViewToggleDetailsKeepsError` (fails with the guard removed) | error text kept; title `<details>`; next load rendered as details |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt on new files and LF copies of edited CRLF files; `go mod tidy -diff`; `make build` | all packages ok (exit 0); vet exit 0; gofmt clean; tidy: the runewidth line matches (only the existing imds marker and CRLF noise differ); build exit 0 |
| Test strength | — | mutations: always wrap; refresh ignores mode; no title marker; no prompt guard; no `failed` guard | each made a LiveView test fail |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not enabled in this WSL distro. Manual tmux runs used `moto_server` on :4566 instead. `smoke.sh` has no describe-view assertions |
| golangci-lint | — | NOT VERIFIED | not installed; gofmt and go vet clean |

## Review

- Level: medium. One fresh independent reviewer (default host subagent, session model; no reviewer target configured), two-pass protocol. The reviewer worked on a saved diff of only this task's changes. All assigned files and callers were checked: `live_view.go`, `helpers.go`, every `enterCmd` caller, `describe.go`, all DAO `Describe` methods, `aws/ec2.go` `GetSingle*`, `ui/search.go`, `ui/keys.go`, the app keyboard, tview `textview.go`/`util.go`, and the aws-sdk-go-v2 ec2 `types.go` field names.
- Verdict: no blocking defects.
- F1 (low, confirmed, fixed): after a describe error, `v` replaced the cow error with the empty last content (or misaligned the stale content). Fixed with a `failed` flag (`live_view.go:88`, `:103`, `:322`); covered by `TestLiveViewToggleDetailsKeepsError`. The same overwrite through `/` exists from the earlier task and is not changed.
- F2 (low, partly fixed): the fixtures were hand-written JSON. `sdk_test.go` now marshals real `ec2.DescribeSecurityGroupsOutput`, `types.Vpc`, `types.Subnet` and `ec2.DescribeInstancesOutput` values, as the DAOs do. The parts that need LocalStack (`make e2e-smoke`) and golangci-lint remain NOT VERIFIED.
- Not changed (reviewer notes below the bar): the current-match index carries across a mode switch, so it can point to a different match; a contrived SG with no fields at all gets two headings with no gap between them.

## Follow-ups (not done)

- The SQS describe is always empty: `GetMessageFromQueue` asks for `MaxNumberOfMessages: 100`, and SQS allows at most 10. The log shows `ReceiveMessage … StatusCode: 400`, the error is dropped, and the view prints `<nil>` (`internal/aws/sqs.go:64`, `internal/dao/sqs.go:44`). The output is also a Go `%v` dump, not JSON, so the details toggle shows it unchanged.
- Against moto, the EC2 list panics on an instance with no `PublicDnsName`, for example one in a custom subnet or a terminated one (`internal/aws/ec2.go:49`). The EBS list panics on a volume with no `SnapshotId` (`internal/aws/ec2.go` `GetVolumes`). Both dereference nil pointers. Real AWS can return these too: a terminated instance has an empty DNS name, and a new empty volume has no snapshot.
- derailed/tview v0.8.0 draws a stray `…` on any box title with color tags (`box.go:398`). This affects the search title.
- Possible extensions: dedicated pages for EBS, ECS and GCP VMs. Add a function to the `renderers` map in `internal/render/details/details.go`.
