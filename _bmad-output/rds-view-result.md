---
title: "RDS DB instance view"
ticket: ""
source: "TASKS-4-TODAY.md item 1"
status: built
interactive: false
review: "medium"
baseline_revision: "43bcb5a3bcaadabbcd8ed37698fa13eb1a29795b"
---

# RDS DB instance view

## Behavior

- New AWS view `:rds`. The aliases `RDS` and `db` open the same view. It lists the RDS DB instances of the region. Aurora cluster members are DB instances, so they are in the list too. Columns:
  - DB-Identifier
  - Cluster: the Aurora cluster of a cluster member; empty for other instances
  - Engine: engine and version, `postgres 16.3`
  - Class: `db.m6g.large`
  - Status: `available`, `creating`, ...
  - Multi-AZ: `yes` / `no`
  - Endpoint: `address:port`. Empty while the instance is being created.
  - Storage-GB: allocated storage. `-` for Aurora, DocumentDB and Neptune: they report 1, and their storage belongs to the cluster.
  - VPC: the VPC of the DB subnet group
  - Created: local time, `2006-01-02 15:04:05`, so a text sort is a time sort
- Keys:

  | Key | Action |
  |---|---|
  | Enter | describe the DB instance |
  | `Shift+I` | sort by DB-Identifier |
  | `Shift+L` | sort by Cluster |
  | `Shift+G` | sort by Engine |
  | `Shift+A` | sort by Class |
  | `Shift+S` | sort by Status |
  | `Shift+T` | sort by Created |
  | Esc | back |

  The shared keys also work: `/` filter, `z` CSV, `?` help. `:rds` is listed in Help → SERVICES.
- Enter opens the describe view in rendered details mode; `j` shows the JSON. The JSON is the `types.DBInstance` of the instance (not the DescribeDBInstances wrapper). The `rds` details renderer shows these sections, in this order:
  - **DB INSTANCE**: identifier, status (with `PercentProgress`), engine and version, class (both with any pending change), DB cluster, replica of, read replicas, DB name, master username, master password (only "in Secrets Manager: <arn> (<status>)" when RDS manages it; the password is never in the API output), IAM DB authentication, deletion protection, license model, created, ARN, resource ID.
  - **STATUS INFO (n)**: only when RDS reports any.
  - **CONNECTIVITY**: endpoint (`address:port`), port (only when there is no endpoint yet and the port is not 0), publicly accessible, VPC, subnet group, subnets with AZ, AZ, secondary AZ, Multi-AZ (with pending), network type, CA certificate.
  - **SECURITY GROUPS (n)**: group ID and status.
  - **STORAGE**: type, encryption (with KMS key). Not for cluster-storage engines: allocated, max allocated (storage autoscaling), IOPS, throughput; a value of 0 (gp2 throughput, no IOPS) is left out. Aurora, DocumentDB and Neptune get the note `The storage belongs to the DB cluster and grows automatically.`
  - **BACKUP & MAINTENANCE**: retention (`0 days (automated backups off)` when off), backup window, latest restorable time, copy tags to snapshots, maintenance window, auto minor upgrade. Cluster-storage engines get the note `Backups of this instance are snapshots of its DB cluster.`
  - **MONITORING**, **PARAMETER & OPTION GROUPS**: only when they have content.
  - **TAGS (n)**: from `TagList`.
  - A section whose fields are all empty is left out, so an instance that is still being created shows no empty headings.
- A failed list (RDS on LocalStack 3.8.1 community answers 501 `InternalFailure`) shows `Listing rds failed: <error>` in the status bar through the existing `Browser.Start` flash. The view stays empty; nothing panics.

## Design

- `internal/aws/rds.go`:
  - `describeDBInstances(cfg, id *string)` (`:88`): the one DescribeDBInstances call site. It reads every page (paginator, `MaxRecords` 100); any page error returns `nil, err`. `id` selects one instance.
  - `GetRDSInstances` (`:55`) maps each `types.DBInstance` to `RDSInstanceResp` (`:25`) with `rdsInstanceRow` (`:105`). Every pointer is read with `aws.ToString` / `ToInt32` / `ToBool`; `DBSubnetGroup` and `Endpoint` are nil-checked.
  - `GetRDSInstanceDescription` (`:70`) returns the indented JSON of the one `types.DBInstance`; an empty result is `DB instance <id> not found`.
  - `RDSInstanceResp` keeps `InstanceArn`, `ClusterId` and the raw `Engine`, which the list does not all show, for the backups drill-down.
  - `UsesClusterStorage(engine)` (`:48`) is exported: true for `aurora*`, `docdb` and `neptune`. The list and details renderers use it, and the backups task needs it to pick instance or cluster snapshots.
- `internal/dao/rds.go`: `List` / `Describe`, the same shape as `dao.MQ`. They return `errNoAWSSession` (declared in `dao/mq.go`) instead of calling AWS with an empty config, and pass API errors through.
- `internal/render/rds.go`: the list renderer. `row.ID` is the DB instance identifier.
- `internal/render/details/rds.go`: `rdsInstance`, registered in `details.go:26`. It reads the field names of the SDK type; `details/rds_test.go` marshals real `types.DBInstance` values, so an SDK rename fails a test.
- `internal/view/rds.go`: the viewer (sort keys, Enter → `describeResource`).
- Registration: `internal/constants.go:73` (`LowercaseRDS`, `UppercaseRDS`, `LowercaseRDSDB`), `internal/config/alias.go:149`, `internal/model/registry.go:90`, `internal/view/registrar.go:58`, `internal/view/help.go:147`, `internal/render/details/details.go:26`.
- Dependency: `github.com/aws/aws-sdk-go-v2/service/rds v1.123.2`. This is the release built against core `aws-sdk-go-v2 v1.43.2`, the version in go.mod, so no other module moved. go.mod gets one line in the direct block, go.sum 2 lines.
- Docs: `README.md:81`, `docs/README.md:57` (table row) and `docs/README.md:213` (RDS section).

## For the backups task (next)

- Add `GetRDSSnapshots(cfg, instanceId)` next to `describeDBInstances` in `internal/aws/rds.go`, with `rds.NewDescribeDBSnapshotsPaginator` and `DBInstanceIdentifier` (automated and manual snapshots; `SnapshotType` filter optional). For an Aurora / DocumentDB / Neptune member (`aws.UsesClusterStorage(engine)`, which also implies a non-empty `ClusterId`), backups are cluster snapshots: `DescribeDBClusterSnapshots` with `DBClusterIdentifier`. DescribeDBSnapshots returns nothing for these instances.
- The selected row ID is the DB instance identifier. The cluster is column 1 (`GetTable().GetSelectedCell(1)`, or describe the instance again), and the engine is column 2 (`"<engine> <version>"`).
- Pattern for the drill-down: `VPC.showSubnets` (`internal/view/vpc.go`) scopes a context value to the injected view and restores the context afterwards; add a `ContextKey` (e.g. `RDSInstanceId`) in `internal/constants.go` and a new resource (constant, alias, registry, registrar) for the snapshot list.
- Keys: lowercase `b` is unbound in the RDS view and fits the convention for drill-down actions (`s` subnets in VPC, `c` copy in MQ). `r` is taken (shared Filter Reset). Avoid Shift C/D/E/P/Q/R/U/W.
- Moto (`uvx --from 'moto[server]' moto_server -p 4566`) serves RDS, including `create-db-snapshot` and `create-db-cluster-snapshot`, for a live check.

## Rulings

- Ruling: aliases are `rds`, `RDS`, `db`. Why: `db` is the short form people type; no other alias uses it. Cost if wrong: drop one `declare` argument.
- Ruling: the list shows every instance DescribeDBInstances returns, Neptune and DocumentDB instances included (they share the RDS API). Why: filtering by engine would hide real instances, and the Engine column names them. Cost if wrong: add an engine filter in `GetRDSInstances`.
- Ruling: cluster-storage engines (Aurora, DocumentDB, Neptune) show `-` in Storage-GB and no allocated/IOPS/throughput in STORAGE. Why: the API reports `AllocatedStorage` 1 for their instances, which would read as 1 GB. Cost: none found.
- Ruling: the describe JSON is the single `types.DBInstance`, not the DescribeDBInstances output. Why: the describe view is per instance; the wrapper adds `DBInstances[0]` nesting and `ResultMetadata`.
- Ruling: no extra action keys (for example copy endpoint). Why: not asked for; the endpoint is in the list and the details. `b` stays free for backups.
- Ruling: sort keys avoid Shift C/D/E/P/Q/R/U/W (tcell v2.13 Ctrl twins). `TestRDSKeysFreeAtAppLevel` checks that no RDS key is bound at app level.
- Ruling: no RDS step in `scripts/e2e/seed.sh` / `smoke.sh`. Why: LocalStack 3.8.1 community does not serve RDS (Pro only), so a smoke step could only assert the failure flash.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "new resource type for RDS" (all registration points) | `constants.go:73`, `alias.go:149`, `registry.go:90`, `registrar.go:58`, `help.go:147`, `details.go:26` | `TestRDSAliases`, `TestRDSRegistered`, `TestNewRDS`; tmux `:rds`, `:db`, `:RDS` against moto_server | the list opens for each alias; `rds` is not defined for GCP |
| Columns (identifier, engine + version, class, status, Multi-AZ, endpoint, storage, VPC, created) | `aws/rds.go:105`, `render/rds.go:33` | `TestGetRDSInstances`, `TestRDSRender`, `TestRDSRenderAuroraAndSparse`; tmux | `orders-db  postgres 16.3 db.m6g.large available yes orders-db.aaaaaaaaaa.us-east-1.rds.amazonaws.com:5432 100 vpc-b5d937f6fb64aaec1 2026-12-25 …` |
| "include Aurora cluster members" | `aws/rds.go:55`, `render/rds.go:64` | `TestGetRDSInstances` (aurora-mysql row), `TestUsesClusterStorage`, `TestRenderRDSInstanceDocDB`, tmux | `shop-aurora-1 shop-aurora aurora-mysql 5.7.mysql_aurora.2.07.2 … -` |
| Pagination | `aws/rds.go:88` | `TestGetRDSInstances` (2 pages, `Marker=tok`, `MaxRecords=100`), `TestGetRDSInstancesPageFails` | 3 rows from 2 requests; a failed second page returns `nil, err` |
| Nil pointer fields and zero values | `aws/rds.go:105`, `:126`, `details/rds.go` | `TestGetRDSInstances` (`new-db` with only id/engine/status), `TestRenderRDSInstanceAuroraAndSparse`, `TestRenderRDSInstanceZeroValues` | no panic; empty cells; no empty section headings; no `Throughput 0 MiB/s` or `Port 0` |
| Enter → rendered details, `j` → JSON | `view/rds.go:36`, `details/rds.go:10` | `TestRenderRDSInstance` (SDK-typed doc), `TestRDSDescribe`, `TestGetRDSInstanceDescription`; tmux Enter, `j` | DB INSTANCE / CONNECTIVITY / SECURITY GROUPS / STORAGE / BACKUP & MAINTENANCE …; `orders-db <json>` title with the DBInstance JSON |
| "keep the DAO/aws layer shaped" for backups | `aws/rds.go:25`, `:48`, `:88` | review of the section "For the backups task" | `ClusterId`, `InstanceArn`, `Engine`, `UsesClusterStorage` available; one DescribeDBInstances call site |
| No crash on LocalStack community | `browser.go` (existing flash), `dao/rds.go:21` | `TestRDSListFails`, `TestRDSListFailureFlashed`; tmux through a proxy that answers DescribeDBInstances with LocalStack's 501 | `😡 Listing rds failed: … InternalFailure: API for service 'rds' not yet implemented or pro feature …`; `grep -ci panic .e2e/cloudlens.log` = 0 |
| Key collisions | `view/rds.go:23` | `TestRDSKeysFreeAtAppLevel`; tmux `L`, `I` | sort arrows on Cluster↑, DB-Identifier↑; app did not quit |
| Other views unchanged | — | tmux `:vpc` after `:rds` | VPC list shown |
| Test strength | — | mutations: drop the `DBSubnetGroup` nil check; read only one page (`aws/rds.go`); `nonZero` that keeps "0" (`details/rds.go`) | each made tests fail (nil-pointer panic; row count / page-error tests; `TestRenderRDSInstanceZeroValues`) |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (new files); `make build` | all packages ok; vet ok; gofmt clean; build ok (all re-run after the review fixes; tmux list + Aurora details re-checked against moto) |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available here; LocalStack 3.8.1 community does not serve RDS in any case |
| golangci-lint | — | NOT VERIFIED | not installed |
| Real AWS account | — | NOT VERIFIED | moto_server and httptest stubs only. moto omits some fields (for example `PubliclyAccessible`, the Aurora member's subnet group), so those rows were checked only with SDK-typed unit tests |

## Review

- Level: medium. One fresh independent reviewer (default host subagent on the session model; no reviewer target configured) ran the two-pass protocol on a saved diff of this task's files, with `_bmad-output/rds-view-intent.md` as the Pass 2 intent.
- Its `Checked:` list covered every assigned file and caller, plus tcell v2.13.10 `key.go`. Nothing was unreadable.
- Verdict: no blocking defects; two Low findings, both confirmed and fixed:
  - F1 (low, fixed): DocumentDB and Neptune instances (also returned by DescribeDBInstances) report `AllocatedStorage` 1 and keep storage and backups in the cluster, but only `aurora*` was special-cased. Now `aws.UsesClusterStorage` (`aws/rds.go:48`) covers all three and is the one predicate for the list and details renderers (the duplicated prefix check in `details/rds.go` is gone). Tests: `TestUsesClusterStorage`, `TestRenderRDSInstanceDocDB`, the `docdb` row in `TestRDSRenderAuroraAndSparse`.
  - F2 (low, fixed): RDS reports `StorageThroughput` 0 for gp2 and `DbInstancePort` 0 for most instances, so the details showed `Throughput 0 MiB/s` / `Port 0`. `nonZero` now drops these for Port, IOPS, throughput and GiB values. `TestRenderRDSInstanceZeroValues` fails on the old code.
- Reviewer notes not acted on: details show RFC3339 UTC times while the list shows local time (same as MQ and EC2 details); the shared registry DAO keeps the last `Init` context (pre-existing pattern).
