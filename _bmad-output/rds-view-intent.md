# Intent: RDS DB instance view (TASKS-4-TODAY.md item 1)

Create a new AWS resource type for RDS: a `:rds` view listing RDS DB instances, including Aurora cluster
members (they are DB instances). Useful columns: DB identifier, engine + version, class, status, Multi-AZ,
endpoint (address:port), storage (GB), VPC, created time. Enter/describe shows the details (the describe view
opens rendered details by default, `j` toggles JSON, following internal/render/details).

Design it so the NEXT task can add a drill-down from an RDS instance into its database backups (DB snapshots);
do not implement backups now, but keep the DAO/aws layer shaped so that is easy.

Constraints: touch every registration point (constant, alias, registry, registrar, dao/render/view files);
aws-sdk-go-v2 only, version compatible with existing v2 modules; handle pagination and nil pointer fields;
zerolog only, never print to stdout/stderr; avoid Shift+letter bindings that collide with Ctrl actions
(tcell v2.13: Shift+C == Ctrl+C quit). LocalStack 3.8.1 community does not serve RDS.
