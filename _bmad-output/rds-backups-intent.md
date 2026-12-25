# Intent: RDS database backups (TASKS-4-TODAY.md "I want to list database backups")

List RDS database backups, building on the `:rds` view (commit b080079, `_bmad-output/rds-view-result.md`):

- A backups view listing DB snapshots (manual + automated, `DescribeDBSnapshots`) and DB cluster snapshots for
  Aurora/DocumentDB/Neptune (`DescribeDBClusterSnapshots`). Useful columns: snapshot ID, DB instance/cluster,
  type (manual/automated/...), engine, status, size GB, encrypted, created time. Enter/describe shows rendered
  details, `j` toggles JSON (existing internal/render/details pattern).
- A standalone alias listing all backups in the region, AND a drill-down from a selected row in `:rds` with
  lowercase `b` that shows only that instance's backups. When `aws.UsesClusterStorage(engine)` is true, use
  DescribeDBClusterSnapshots with DBClusterIdentifier (DescribeDBSnapshots returns nothing for those); otherwise
  DescribeDBSnapshots with DBInstanceIdentifier. Scope the context value to the opened view (like
  `VPC.showSubnets`, new ContextKey). Show the `b` hint in the RDS view's key hints/help.
- Paginate, guard nil pointer fields.
- Optional: AWS Backup recovery points, only if cheap and clean (no new SDK module of questionable value).

Constraints: touch every registration point (constant, alias, registry, registrar, dao/render/view files);
aws-sdk-go-v2 only; zerolog only, never stdout/stderr; avoid Shift+letter sort keys whose Ctrl twin is bound
(tcell v2.13: Shift+C == Ctrl+C quit), mirror TestRDSKeysFreeAtAppLevel. LocalStack 3.8.1 community does not
serve RDS.
