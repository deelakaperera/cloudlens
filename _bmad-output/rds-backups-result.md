---
title: "RDS database backups view"
ticket: ""
source: "_bmad-output/rds-backups-intent.md (TASKS-4-TODAY.md \"I want to list database backups\")"
status: built
interactive: false
review: "medium"
baseline_revision: "b0800794a4cae8a9d57acb00a6ea3a49e13cd1cb"
---

# RDS database backups view

## Behavior

- New AWS view `:rds:b`. The aliases `RDS:B`, `rdssnap` and `dbbackups` open the same view. It lists the RDS backups of the region:
  - DB snapshots: automated and manual (`DescribeDBSnapshots` without a type), plus AWS Backup snapshots (`SnapshotType=awsbackup`, which the untyped call leaves out).
  - DB cluster snapshots: automated and manual (`DescribeDBClusterSnapshots`), for Aurora, DocumentDB, Neptune and Multi-AZ DB clusters.
- Columns:
  - Snapshot-ID
  - Source: the DB instance or DB cluster
  - Kind: `instance` or `cluster`
  - Type: `manual`, `automated`, `awsbackup`, ...
  - Engine: engine and version
  - Status: shows progress while the snapshot is made, for example `creating (45%)`
  - Size-GB: `-` for Aurora, DocumentDB and Neptune, the same as `:rds`
  - Encrypted: `yes` / `no`
  - Created: local time, `2006-01-02 15:04:05`
- Keys in `:rds:b`:

  | Key | Action |
  |---|---|
  | Enter | describe the snapshot (rendered details; `j` shows the JSON) |
  | `Shift+I` | sort by Snapshot-ID |
  | `Shift+O` | sort by Source |
  | `Shift+K` | sort by Kind |
  | `Shift+Y` | sort by Type |
  | `Shift+G` | sort by Engine |
  | `Shift+S` | sort by Status |
  | `Shift+T` | sort by Created |
  | Esc | back |

- `:rds` gets the key `b` (**View Backups**), which shows in the key hints. It opens `:rds:b` for the selected DB instance only:
  - DB snapshots of the instance (`DBInstanceIdentifier`), unless `aws.UsesClusterStorage(engine)`.
  - DB cluster snapshots of its cluster (`DBClusterIdentifier`), when the Cluster column is not empty.
  - The filter applies only to that view. A later `:rds:b` lists the whole region again. The flash message names the instance, and the cluster when there is one.
- The describe document is the `types.DBSnapshot` or `types.DBClusterSnapshot` itself. The `rds:b` details renderer shows these sections:
  - **DB SNAPSHOT** / **DB CLUSTER SNAPSHOT**: identifier, type, status with progress, DB instance or cluster, engine, engine mode, created, database time, originally created (for copies), copied from, source region, ARN, resource ID.
  - **STORAGE**: size, type, IOPS and throughput (none of these for cluster-storage engines, which get a note instead), and encryption with the KMS key.
  - **SOURCE DATABASE**: VPC, AZ(s), port, master username, license, IAM auth, option group, time zone, backup retention and window, instance or cluster created.
  - **TAGS**.
- `:rds:b` is listed in Help → SERVICES. A failed list is flashed as `Listing rds:b failed: <error>` (for example, LocalStack community does not serve RDS).

## Design

- `internal/aws/rds_backup.go`
  - `GetRDSBackups(cfg, RDSBackupSource)` (`:104`): the zero source lists the whole region. `wantsInstanceSnapshots` / `wantsClusterSnapshots` (`:90`) choose the APIs. Any failed page fails the whole list. Rows are deduplicated by key.
  - `describeDBSnapshots` / `describeDBClusterSnapshots` (`:210`, `:225`): SDK paginators, `MaxRecords` 100.
  - `rdsSnapshotRow` / `rdsClusterSnapshotRow` read every pointer with `aws.To*`.
  - `RDSBackupKey` (`:66`): the row key is `snapshot/<id>` or `cluster-snapshot/<id>`, because DB snapshot and cluster snapshot identifiers are separate namespaces. `GetRDSBackupDescription(cfg, key)` (`:147`) parses this key.
  - `rdsSnapshotTypeOf(id, cluster)` sends `SnapshotType=automated` for `rds:` ids and `awsbackup` for `awsbackup:` DB snapshots (the API wants the type for automated snapshots). Cluster snapshots never get `awsbackup`: the cluster API has no such type.
- `internal/dao/rds_backup.go`: reads `internal.RDSBackupSource` (a new ContextKey) from the context.
- `internal/render/rds_backup.go`: the list renderer. `row.ID` is the key; column 0 shows the plain snapshot ID.
- `internal/view/rds_backup.go`: the view. Enter describes `GetRowID(selected)`, which is the key, not the cell text.
- `internal/view/rds.go`:
  - `b` → `backupsCmd`
  - `rdsBackupSource(id, clusterCell, engineCell)` builds the source from the row.
  - `showBackups` follows `VPC.showSubnets`: it sets the context, injects the view, then restores the context.
- Registration:
  - `internal/constants.go:28` (ContextKey) and `:77` (`rds:b`, `RDS:B`, `rdssnap`, `dbbackups`)
  - `internal/config/alias.go:150`
  - `internal/model/registry.go:94`
  - `internal/view/registrar.go:61`
  - `internal/view/help.go:151`
  - `internal/render/details/details.go:27`
- Docs: `README.md` (feature line), `docs/README.md` (table row and the "RDS backups" section; the RDS section points to `b`).
- No new module: go.mod and go.sum are unchanged.

## Rulings

- Ruling: the resource is `rds:b` with aliases `RDS:B`, `rdssnap`, `dbbackups`. Why: `<service>:<letter>` matches `ec2:S`, `ec2:i` and `iam:r`; the two words are easy to type and clash with nothing. Cost if wrong: change the `declare` line.
- Ruling: AWS Backup recovery points come only as RDS `awsbackup` DB snapshots, from a second `DescribeDBSnapshots` call. The `service/backup` module is not added. Why: it costs one extra call in the same SDK, and these snapshots are the RDS side of AWS Backup's RDS recovery points. Not covered: AWS Backup recovery points that are not RDS snapshots (continuous backups / PITR, vault copies). Cost if wrong: an extra paginated call per list; remove the loop entry.
- Ruling: an instance in a cluster that is not a cluster-storage engine (Multi-AZ DB cluster) gets both its DB snapshots and its cluster's snapshots. Why: Multi-AZ DB cluster backups are cluster snapshots, but the instance engine is `mysql`/`postgres`. Cost: one extra call that may return nothing.
- Ruling: describe derives `SnapshotType` from the id prefix (`rds:` → automated, DB `awsbackup:` → awsbackup) and does not carry the type in the row key. Why: automated and AWS Backup snapshot names follow these patterns, and manual identifiers cannot contain `:`. This keeps the key and the describe title readable. Cost if wrong: Enter on such a row shows "not found"; the list is not affected.
- Ruling: Size-GB is `-` for Aurora/DocumentDB/Neptune snapshots, the same as `:rds`. Why: their `AllocatedStorage` is a placeholder (moto reports 1).
- Ruling: sort keys are `Shift+I/O/K/Y/G/S/T`. None has an app-level Ctrl twin. `TestRDSBackupKeysFreeAtAppLevel` checks this, and `TestRDSKeysFreeAtAppLevel` now also covers `b`.
- Ruling: there is no `scripts/e2e` smoke step. Why: LocalStack 3.8.1 community does not serve RDS (the same ruling as the `:rds` task).

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "backups view listing DB snapshots (manual + automated) and DB cluster snapshots" | `aws/rds_backup.go:104`, `render/rds_backup.go:34` | `TestGetRDSBackupsRegion`, `TestRDSBackupRender*`; tmux `:rds:b` against moto_server | 5 DB snapshots (automated + manual) and 2 Aurora cluster snapshots listed with Kind `instance`/`cluster` |
| "Useful columns" | `render/rds_backup.go:17` | `TestRDSBackupRender`, `TestRDSBackupRenderClusterAndSparse`, `TestRDSBackupStatus`; tmux | `orders-before-upgrade orders-db instance manual postgres 16.3 available 100 yes 2026-12-25 22:22:28`; Aurora `-` size; `creating (45%)` (unit) |
| "Enter/describe shows rendered details, `j` toggles JSON" | `view/rds_backup.go:40`, `details/rds_backup.go:12`, `aws/rds_backup.go:147` | `TestRenderRDSDBSnapshot`, `TestRenderRDSClusterSnapshot`, `TestRenderRDSSnapshotSparse`, `TestGetRDSBackupDescription`, `TestRDSBackupDescribe`; tmux Enter on automated DB snapshot, manual and automated cluster snapshot, then `j` | DB SNAPSHOT / STORAGE / SOURCE DATABASE / TAGS pages; `snapshot/rds:orders-db-… <json>` title with the DBSnapshot JSON |
| "standalone alias listing all backups in the region" | `constants.go:77`, `config/alias.go:150` | `TestRDSBackupAliases`; tmux `:rds:b`, `:rdssnap`, `:dbbackups` | all three open the full list; `rds:b` is not defined for GCP |
| "drill-down from `:rds` with lowercase `b`, only that instance's backups" | `view/rds.go:57`, `:69`, `:77`; `aws/rds_backup.go:90` | `TestRDSBackupSourceOfRow`, `TestGetRDSBackupsOfInstance` (plain, Aurora, Neptune, Multi-AZ cluster), `TestRDSBackupList`; tmux `b` on `orders-db` and `shop-aurora-1` | `orders-db` → its 2 DB snapshots; `shop-aurora-1` → the 2 `shop-aurora` cluster snapshots only (moto's `rds:shop-aurora-1-…` DB snapshot is excluded); list unchanged after auto-refresh |
| "UsesClusterStorage → DescribeDBClusterSnapshots with DBClusterIdentifier, else DescribeDBSnapshots with DBInstanceIdentifier" | `aws/rds_backup.go:90-96` | `TestGetRDSBackupsOfInstance` asserts the exact request list | Aurora member: one `DescribeDBClusterSnapshots DBClusterIdentifier=shop-aurora`; postgres: `DescribeDBSnapshots DBInstanceIdentifier=orders-db` (+awsbackup) |
| "Scope the context value to the opened view (new ContextKey)" | `constants.go:28`, `view/rds.go:77` | `TestRDSShowBackupsScopesSource`; tmux `:rds:b` after a drill-down | app context has no source afterwards; the browser's context holds it; `:rds:b` lists all 7 again |
| "Show the `b` hint in the RDS view's key hints/help" | `view/rds.go:38`, `view/help.go:151` | `TestRDSBackupsKey`; tmux header and `?` | `<b> View Backups` in the hints; `rds:b  View RDS backups (DB and cluster snapshots)` in Help |
| "Paginate" | `aws/rds_backup.go:210`, `:225` | `TestGetRDSBackupsRegion` (2 pages each, `Marker`, `MaxRecords=100`), `TestGetRDSBackupsPageFails` (3 cases) | all pages read; any failed page → `nil, err` |
| "guard nil pointer fields" | `aws/rds_backup.go:239`, `:256`; `details/rds_backup.go` | `snapBare` row in `TestGetRDSBackupsRegion`, `TestRDSBackupRenderClusterAndSparse`, `TestRenderRDSSnapshotSparse` | no panic, empty cells, no empty sections |
| "AWS Backup recovery points (optional)" | `aws/rds_backup.go:115` | `TestGetRDSBackupsRegion` (awsbackup request, dedupe), `TestGetRDSBackupDescription` (`snapshot/awsbackup:job-1`, `cluster-snapshot/awsbackup:job-2` without a type) | included as `awsbackup` DB snapshots; no new module |
| Every registration point | constants, alias, registry, registrar, details, help | `TestRDSBackupRegistered`, `TestRDSBackupAliases` | viewer is `*RDSBackup`; DAO and renderer are not nil |
| Key collisions | `view/rds_backup.go:23` | `TestRDSBackupKeysFreeAtAppLevel`, `TestRDSKeysFreeAtAppLevel`; tmux `K Y O I G S T` | sort arrow on each column; the app did not quit |
| List failure flashed | `browser.go` (existing), `dao/rds_backup.go:25` | `TestRDSBackupListFailureFlashed`, `TestRDSBackupListFails` | `Listing rds:b failed: …` |
| Test strength | — | mutations: no dedupe; ignore engine in `wantsInstanceSnapshots`; no `automated` type; read one page; `awsbackup` type on cluster describe | each made a test fail |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (new/LF files; CRLF files checked after stripping CR); `make build` | all ok, re-run after the review fix; tmux re-check after the fix (details, cluster describe, Aurora drill-down); `grep -ci panic .e2e/cloudlens.log` = 0 |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available here; the smoke test has no RDS step, and LocalStack community does not serve RDS |
| golangci-lint | — | NOT VERIFIED | not installed |
| Real AWS account | — | NOT VERIFIED | only moto_server and httptest stubs. AWS Backup snapshots (moto has none) and the id-prefix → SnapshotType rule were checked only with stubs |

## Review

- Level: medium. One fresh independent reviewer (the default host subagent on the session model; no reviewer target configured) ran the two-pass protocol on a saved LF diff of this task. Pass 2 used `_bmad-output/rds-backups-intent.md` as the intent.
- Its `Checked:` list covers every assigned file, plus the callers, the SDK input docs, AGENTS.md and CONTRIBUTING.md.
- Findings:
  - F1 (medium, confirmed, fixed): `GetRDSBackupDescription` sent `SnapshotType=awsbackup` to `DescribeDBClusterSnapshots` for an `awsbackup:` cluster snapshot, and that API has no such type. `rdsSnapshotTypeOf(id, cluster)` now sends `awsbackup` only for DB snapshots. The new `cluster-snapshot/awsbackup:job-2` case in `TestGetRDSBackupDescription` fails on the old code.
  - F2 (low, verification gap, not fixable here): `make e2e-smoke` and `golangci-lint` were not run. Both are recorded as NOT VERIFIED above: there is no Docker, golangci-lint is not installed, and the smoke test has no RDS step.
- Verdict after the fix: no open defects.
