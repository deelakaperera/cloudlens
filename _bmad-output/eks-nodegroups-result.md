---
title: "EKS clusters view with managed node group drill-down"
ticket: ""
source: "_bmad-output/eks-nodegroups-intent.md (TASKS-4-TODAY.md \"Next implement EKS; where i will be able to find compute node groups.\")"
status: built
interactive: false
review: "medium"
baseline_revision: "12c90c40902673b9065f653e7bb39c9e8674da45"
---

# EKS clusters view with managed node group drill-down

## Behavior

- New AWS view `:eks` (alias `EKS`). It lists the EKS clusters of the region. Columns:
  - Name
  - Status
  - Version: the Kubernetes version
  - Platform: the EKS platform version, for example `eks.7`
  - Endpoint: a short form of the API server URL. The scheme, the trailing `/` and `.eks.amazonaws.com(.cn)` are removed, and an ID longer than 12 characters is cut to 8: `A95FBC0B….gr7.us-east-1`. The details page shows the full URL.
  - VPC
  - Node-Groups: the number of managed node groups, or `?` when ListNodegroups fails
  - Created: local time, `2006-01-02 15:04:05`
- New AWS view `:eks:n` (aliases `EKS:N`, `nodegroups`, `ng`). It lists the managed node groups of every cluster in the region. Columns:
  - Name, Cluster, Status
  - Capacity: `ON_DEMAND`, `SPOT` or `CAPACITY_BLOCK`
  - Instance-Types: the first type and how many more, `m6i.large (+1)`
  - AMI-Type
  - Desired, Min, Max: empty when the value is nil
  - Version, Release, Created
- Keys:

  | View | Key | Action |
  |---|---|---|
  | `:eks` | Enter | describe the cluster (rendered details; `j` shows the JSON) |
  | `:eks` | `n` | **View Node Groups**: opens `:eks:n` for the selected cluster only |
  | `:eks` | `Shift+N` / `S` / `V` / `G` / `T` | sort by Name / Status / Version / Node-Groups / Created |
  | `:eks:n` | Enter | describe the node group (rendered details; `j` shows the JSON) |
  | `:eks:n` | `Shift+N` / `L` / `S` / `Y` / `I` / `A` / `V` / `T` | sort by Name / Cluster / Status / Capacity / Instance-Types / AMI-Type / Version / Created |
  | both | Esc | back |

- The `n` drill-down applies only to the view it opens. A later `:eks:n` lists the whole region again, and the flash message names the cluster.
- The cluster details renderer (`eks`) works on `types.Cluster` and shows these sections:
  - **CLUSTER**: name, status, Kubernetes and platform version, support type, created, deletion protection, cluster role, ARN, ID.
  - **API SERVER ENDPOINT**: URL, public access with its CIDRs, private access, OIDC issuer, authentication mode.
  - **NETWORKING**: VPC, subnets, security groups, cluster security group, IP family, service CIDRs.
  - **CONTROL PLANE LOGGING**: enabled and disabled log types, or `(not reported)`.
  - **ENCRYPTION**: the KMS key and the resources it encrypts.
  - **EKS AUTO MODE**: only when Auto Mode is on.
  - **HEALTH ISSUES**: only when there are issues.
  - **TAGS**.
- The node group details renderer (`eks:n`) works on `types.Nodegroup` and shows these sections:
  - **NODE GROUP**: name, cluster, status, capacity type, instance types, AMI type, disk size, versions, created, modified, ARN.
  - **SCALING**: desired, min, max, max unavailable, update strategy, node auto repair.
  - **NODES**: node role, launch template (name or ID, version), Auto Scaling groups, subnets.
  - **REMOTE ACCESS**: SSH key, source security groups, remote access security group.
  - **KUBERNETES LABELS (n)**, **KUBERNETES TAINTS (n)** and **HEALTH ISSUES (n)**: always shown, `(none)` when empty.
  - **TAGS**.
- Help → SERVICES lists `eks` and `eks:n`. When a list fails, the existing `Browser.Start` flash shows `Listing eks failed: <error>` (LocalStack community does not serve EKS).

## Design

- `internal/aws/eks.go`
  - `GetEKSClusters` (`:84`): paginated ListClusters, then a DescribeCluster and a paginated ListNodegroups for each cluster.
  - `GetEKSNodegroups(cfg, cluster)` (`:141`): `""` covers the whole region (ListClusters, then ListNodegroups for each cluster, then DescribeNodegroup for each node group); a cluster name covers only that cluster.
  - `GetEKSClusterDescription` and `GetEKSNodegroupDescription` (`:127`, `:210`) return the SDK struct as indented JSON.
  - `EKSNodegroupKey` (`:75`): the row key `<cluster>/<node group>`. Node group names are unique only within their cluster, and neither name can contain `/`.
  - `eksParallel` (`:296`): at most `eksConcurrency = 8` calls at a time. Rows keep their order, and the error with the lowest index wins.
  - `isEKSNotFound` (`:289`): a cluster or node group deleted between list and describe is left out. The exception is a drill-down into a cluster that is gone, which returns the error.
  - Nil pointers are read with `aws.To*`, and a nil scaling config stays nil.
- `internal/dao/eks.go`: the `EKS` and `EKSNodegroup` DAOs. `EKSNodegroup.List` reads `internal.EKSNodegroupCluster`, a new ContextKey (a string).
- `internal/render/eks.go`: the two renderers, plus `eksEndpoint` and `eksSize`. `firstAndMore` is reused from `render/cloudfront.go`.
- `internal/view/eks.go`:
  - `EKS`: `n` → `nodegroupsCmd` → `showNodegroups`, which sets the context, injects the view and restores the context with a defer, the same as `RDS.showBackups` and `VPC.showSubnets`.
  - `EKSNodegroup`: Enter describes the row ID (the key), not the Name cell.
- `internal/render/details/eks.go`: `eksCluster` and `eksNodegroup`, plus `writeMapTable`. `writeMapTags` in `mq.go` now calls `writeMapTable` (review F2).
- Registration:
  - `internal/constants.go:29` (ContextKey) and `:88-93` (`eks`, `EKS`, `eks:n`, `EKS:N`, `nodegroups`, `ng`)
  - `internal/config/alias.go:152-153`
  - `internal/model/registry.go:102-109`
  - `internal/view/registrar.go:67-72`
  - `internal/view/help.go:158-165`
  - `internal/render/details/details.go:29-30`
- Module: `github.com/aws/aws-sdk-go-v2/service/eks v1.90.2`. Its go.mod requires core v1.43.2, configsources v1.4.33, endpoints/v2 v2.7.33 and smithy-go v1.27.5, which are the repo's versions, so no other module moves. go.mod gets one line and go.sum two.
- Docs: `README.md` (feature line); `docs/README.md` (two table rows and the "EKS" and "EKS node groups" sections).

## Rulings

- Ruling: the aliases are `eks`/`EKS` and `eks:n`/`EKS:N`/`nodegroups`/`ng`. Why: `<service>:<letter>` matches `rds:b` and `ec2:S`, and the letter matches the drill-down key. No existing alias or command uses these names (`n` stays the "no" answer of prompts; tested). Cost if wrong: change the `declare` line.
- Ruling: the drill-down key is `n`. Why: in table views it is used only by the describe/live view (Next Match), which is a different view. It is a lowercase key, so it has no Ctrl twin. Cost if wrong: one binding.
- Ruling: the Node-Groups column is shown. Why: one ListNodegroups call (only names) per cluster runs in the same worker as DescribeCluster, so it is cheap. A failed count shows `?` and does not fail the cluster list. Cost: 2 calls per cluster on every 20 s refresh.
- Ruling: bounded concurrency is 8 for DescribeCluster/ListNodegroups/DescribeNodegroup. Why: the list APIs return only names, so this is N+1. 8 keeps a 50-cluster account at about 7 rounds and stays well under the EKS API rate limits. The SDK's standard retryer absorbs throttling. Cost if wrong: change `eksConcurrency`.
- Ruling: a resource deleted between list and describe (ResourceNotFoundException) is skipped. Any other error fails the whole list, the same as the RDS views ("any failed page fails the list").
- Ruling: there is no `c` "copy endpoint" key. Why: the column holds a shortened endpoint, and the full URL is in the details. It was not asked for. Cost: small follow-up if wanted.
- Ruling: Fargate profiles and EKS add-ons are not listed. Why: the task asks for managed compute node groups. Self-managed node groups have no EKS API.
- Ruling: there is no `scripts/e2e` smoke step. Why: LocalStack 3.8.1 community does not serve EKS (the same as RDS and CloudFront).

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "`:eks` view listing EKS clusters" with name/status/version/platform/endpoint (compact)/VPC/created | `aws/eks.go:84`, `render/eks.go:17-75` | `TestGetEKSClusters`, `TestEKSRender`, `TestEKSRenderSparse`, `TestEKSEndpoint`; tmux `:eks` against moto_server | `dev ACTIVE 1.19 eks.4 Z92p3iDe….XLS.us-east-1 1 2026-12-25 23:02:53` and `prod ACTIVE 1.30 … 2 …` |
| "node group count if cheap" | `aws/eks.go:98-105` | `TestGetEKSClusters` (locked → `NodeGroupsErr`), `TestEKSRenderSparse` (`?`), `TestEKSList` | counts 3/2/1 match the stubs and moto; a failed list shows `?` |
| "check aliases don't clash" | `constants.go:88-93`, `config/alias.go:152-153` | `TestEKSAliases`; tmux `:eks`, `:EKS`, `:eks:n`, `:EKS:N`, `:ng`, `:nodegroups` | all resolve; not defined for GCP; `n` is not an alias |
| "Enter shows rendered details (VPC config/subnets/SGs, endpoint access, logging, OIDC issuer, ARN, tags)" | `render/details/eks.go:10`, `view/eks.go:40` | `TestRenderEKSCluster`, `TestRenderEKSClusterSparse`, `TestRenderEKSClusterAutoModeAndLoggingOff`, `TestEKSDescribe`; tmux Enter on `prod` | CLUSTER / API SERVER ENDPOINT / NETWORKING / CONTROL PLANE LOGGING / TAGS (2) rendered from the moto cluster |
| "`j` toggling JSON" | existing describe view | tmux `j` on the `prod` details | `prod <json>` title with the `types.Cluster` JSON |
| "lowercase key on a cluster row (e.g. `n`) opens that cluster's node groups" | `view/eks.go:36`, `:54`, `:66` | `TestNewEKS` (binding and hint), `TestEKSShowNodegroupsScopesCluster`, `TestEKSNodegroupList/drill_down`, `TestGetEKSNodegroupsOfCluster`; tmux `n` on `prod` and on `dev` | `prod` → spot, system; `dev` → system only; flash `Node groups of EKS cluster prod` |
| "standalone node-groups resource … across all clusters (with a Cluster column)" | `aws/eks.go:141`, `render/eks.go:80` | `TestGetEKSNodegroupsRegion`, `TestEKSNodegroupList/no_cluster…`; tmux `:eks:n` after a drill-down | all 3 node groups of both clusters; the app context is restored |
| "follow how RDS backups did it (context key, scoped like VPC.showSubnets)" | `constants.go:29`, `view/eks.go:66-76`, `dao/eks.go:66` | `TestEKSShowNodegroupsScopesCluster` (fails when the defer restore is removed) | the browser context holds `prod`; the app context does not |
| Node group columns | `render/eks.go:80-121` | `TestEKSNodegroupRender`, `TestEKSNodegroupRenderSparse`; tmux | `system prod ACTIVE ON_DEMAND m6i.large (+1) AL2023_x86_64_STANDARD 3 2 6 1.19 1.19.8-20210414 …` |
| Node group details (scaling, subnets, labels, taints, launch template, remote access, health issues, ASG names, node role) | `render/details/eks.go:118` | `TestRenderEKSNodegroup`, `TestRenderEKSNodegroupSparse`; tmux Enter on `prod/system` | every section rendered; moto's ASG, remote access SG and labels shown |
| "Paginate all List calls" | `aws/eks.go:232`, `:246` | `TestGetEKSClusters` (nextToken on both lists, maxResults=100), `TestGetEKSClustersFails/list_page_2`, `TestGetEKSNodegroupsFails/list_page_2` | all pages read; a failed page fails the list |
| "guard nil pointer fields" | `aws/eks.go:317-358`, `render/eks.go:124` | `bare` cluster and `bare-ng` stubs, sparse render and details tests | no panic; empty cells; nil sizes are empty, not `0` |
| "keep the N+1 Describe calls reasonable (bounded concurrency)" | `aws/eks.go:25`, `:296` | `TestGetEKSNodegroupsBoundedConcurrency` (30 describes, 20 ms each) | peak in flight ≤ 8 and > 1; order kept; fails with an unbounded semaphore |
| Every registration point | constants, alias, registry, registrar, help, details | `TestEKSRegistered`, `TestEKSAliases`; tmux `?` | viewers are `*EKS` / `*EKSNodegroup`; DAOs and renderers are not nil |
| Key collisions (Shift == Ctrl in tcell v2.13) | `view/eks.go:27`, `:92` | `TestEKSKeysFreeAtAppLevel`; tmux `Y I A V T L S N` in `:eks:n`, `S V T N G` in `:eks` | a sort arrow on each column; the app did not quit |
| List failure flashed | `browser.go` (existing) | `TestEKSListFailureFlashed`, `TestEKSListFails` | `Listing eks failed: …`, `Listing eks:n failed: …` |
| Test strength | — | mutations: unbounded semaphore; skip NotFound on the drill-down; no clusterName fallback; no context restore | each made a test fail |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt on the new and changed files (LF); `make build` | all ok, re-run after the review fixes; tmux re-check after the fixes; `grep -ci panic .e2e/cloudlens.log` = 0 |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available; LocalStack community does not serve EKS |
| golangci-lint | — | NOT VERIFIED | not installed |
| Real AWS account | — | NOT VERIFIED | only moto_server and httptest stubs. Real endpoint format, throttling with many clusters, and Auto Mode, health and launch template data were checked only with stubs |

## Review

- Level: medium. One fresh independent reviewer ran the two-pass protocol on a saved LF diff of this task. It was the default host subagent on the session model; no reviewer target is configured. Pass 2 used `_bmad-output/eks-nodegroups-intent.md`.
- Its `Checked:` list covers every assigned file, plus the callers, the eks@v1.90.2 types and go.mod, AGENTS.md, CONTRIBUTING.md and smoke.sh.
- Findings:
  - F1 (low, confirmed, fixed): "API SERVER ENDPOINT" printed a bare heading when the cluster document has no endpoint data. It now uses `section()`. `TestRenderEKSClusterSparse` asserts the heading is absent, and that assertion fails on the old code.
  - F2 (low, duplication, fixed): `writeMapTable` duplicated `writeMapTags`. `writeMapTags` (mq.go) now calls `writeMapTable(p, "TAGS", …)`. The MQ details tests still pass.
  - Unverifiable: behavior under real-account throttling. Recorded as NOT VERIFIED above.
- Verdict after the fixes: no open defects.
