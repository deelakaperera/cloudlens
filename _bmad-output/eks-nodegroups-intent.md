# Intent: EKS with compute node groups (TASKS-4-TODAY.md "Next implement EKS; where i will be able to find compute node groups.")

Add an Amazon EKS view and a managed node group view:

- `:eks` view (check aliases don't clash) listing EKS clusters: name, status, Kubernetes version, platform
  version, endpoint (compact), VPC, node group count if cheap (otherwise skip and record why), created. Enter shows
  rendered details (VPC config/subnets/security groups, endpoint access, logging, OIDC issuer, ARN, tags) with `j`
  toggling JSON (existing internal/render/details pattern).
- Drill-down: a lowercase key on a cluster row (e.g. `n` — check it is free and fits conventions) opens that
  cluster's managed compute node groups. Also provide a standalone node-groups resource reachable by alias that lists
  node groups across all clusters in the region (with a Cluster column), filtered to one cluster when reached via the
  drill-down — follow how RDS backups did it (`b` in `:rds`, context key `internal.RDSBackupSource`, scoped like
  `VPC.showSubnets`). Node group columns e.g.: name, cluster, status, capacity type (ON_DEMAND/SPOT), instance types,
  AMI type, desired/min/max size, Kubernetes version/release, created. Node group details: scaling config, subnets,
  labels, taints, launch template, remote access, health issues, ASG names, node role.
- APIs: ListClusters/DescribeCluster, ListNodegroups/DescribeNodegroup (aws-sdk-go-v2 service/eks). Paginate all List
  calls, guard nil pointer fields, and keep the N+1 Describe calls reasonable (bounded concurrency is fine; record the
  choice).

Constraints: touch every registration point (constant, alias + alias_test, registry, registrar, help SERVICES,
details registration, dao/render/view files); aws-sdk-go-v2 only, `service/eks` at the release built against core
aws-sdk-go-v2 v1.43.2 (no other module moves); zerolog only, never stdout/stderr; avoid Shift+letter sort keys whose
Ctrl twin is bound (tcell v2.13: Shift+C == Ctrl+C quit), add the key-collision test. Update README.md and
docs/README.md. LocalStack 3.8.1 community does not serve EKS.
