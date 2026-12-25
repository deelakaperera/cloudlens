---
title: "CloudFront (CDN) distributions view"
ticket: ""
source: "_bmad-output/cdn-cloudfront-intent.md (TASKS-4-TODAY.md \"Add CDN service\")"
status: built
interactive: false
review: "medium"
baseline_revision: "b093efd51bbb339c13ad3ef56f5d2d8e9d98cadb"
---

# CloudFront (CDN) distributions view

## Behavior

- New AWS view `:cloudfront`. The aliases `CLOUDFRONT`, `cf`, `CF`, `cdn` and `CDN` open the same view. No other alias or `:` command used these names (`--cf` is only a flag of `cloudlens gcp`). It lists the CloudFront distributions of the account. Columns:
  - ID
  - Domain-Name: `xxx.cloudfront.net`
  - Aliases: the alternate domain names (CNAMEs), compact: the first one and how many more, `www.example.com (+1)`
  - Origins: the origin domain names, compact in the same way
  - Status: `Deployed`, `InProgress`; a staging distribution gets ` (staging)`
  - Enabled: `yes` / `no`
  - Price-Class: `All`, `200`, `100` (the `PriceClass_` prefix is dropped)
  - HTTP: `http2`, `http2and3`, ...
  - WAF: the web ACL name of a WAF (v2) ARN; a WAF Classic ID as is
  - Comment
  - Last-Modified: local time, `2006-01-02 15:04:05`, so a text sort is a time sort
- Keys:

  | Key | Action |
  |---|---|
  | Enter | describe the distribution (rendered details; `j` shows the JSON) |
  | `c` | copy the CloudFront domain name to the clipboard (also flashed) |
  | `Shift+I` | sort by ID |
  | `Shift+N` | sort by Domain-Name |
  | `Shift+A` | sort by Aliases |
  | `Shift+O` | sort by Origins |
  | `Shift+S` | sort by Status |
  | `Shift+M` | sort by Comment |
  | `Shift+T` | sort by Last-Modified |
  | Esc | back |

  The shared keys also work: `/` filter, `z` CSV, `?` help. `:cloudfront` is listed in Help → SERVICES.
- The describe document is the `types.Distribution` of GetDistribution plus `Tags` (ListTagsForResource; `TagsError` when that call fails, and the distribution still shows). The `cloudfront` details renderer shows these sections:
  - **DISTRIBUTION**: ID, domain name, status, enabled, comment, staging (only when yes), continuous deployment policy, price class, HTTP versions, IPv6, default root object, WAF web ACL (name and ARN), invalidations running (not when 0), last modified, ARN.
  - **ALTERNATE DOMAIN NAMES (n)**: one per line, or a note that the distribution answers on its CloudFront domain only.
  - **VIEWER CERTIFICATE**: ACM / IAM / CloudFront default certificate, SSL support method, minimum TLS.
  - **ORIGINS (n)**: per origin: domain, path, type (S3 / custom / VPC origin), protocol policy, ports, TLS to origin, origin access control, origin access identity, VPC origin, Origin Shield, connection attempts and timeout, read and keep-alive timeouts (custom, S3 or VPC origin config), custom header names. Header values are not shown: origins often use them as a shared secret (the raw JSON on `j` still has them).
  - **ORIGIN GROUPS (n)**: only when there are any.
  - **CACHE BEHAVIORS (n)**: table of the default behavior (`Default (*)`) and the path behaviors: path, origin, viewer protocol, allowed methods, cache policy (the three documented managed policy IDs are named; legacy settings show `legacy, TTL min/default/max`), compress, CloudFront Functions and Lambda@Edge (`λ`).
  - **CUSTOM ERROR RESPONSES (n)**: only when there are any.
  - **RESTRICTIONS**: geo restriction (`none`, `allow: US, CA`, `block: ...`).
  - **LOGGING**: standard logs on/off, bucket, prefix, cookies.
  - **TAGS (n)**.
- A failed list (LocalStack 3.8.1 community does not serve CloudFront) is flashed as `Listing cloudfront failed: <error>` through the existing `Browser.Start` flash.

## Design

- `internal/aws/cloudfront.go`
  - `CloudFrontAPIRegion(region)` (`:54`): `cn-northwest-1` for a `cn-` region, else `us-east-1`.
  - `cloudFrontClient(cfg)` (`:64`): `cloudfront.NewFromConfig` with `o.Region = CloudFrontAPIRegion(cfg.Region)`. So the client calls (and signs for) the global API whatever region is selected. This also applies to the LocalStack custom endpoint resolver of `GetLocalstackCfg`, which signs with the region it is given.
  - `GetCloudFrontDistributions` (`:72`): a Marker/NextMarker loop, `MaxItems` 100. It stops when `IsTruncated` is false, `NextMarker` is empty, or the marker does not move (no endless loop on a bad server). Any failed page returns `nil, err`.
  - `cloudFrontDistributionRow` (`:148`) reads every pointer with `aws.To*`; `Aliases` and `Origins` are nil-checked.
  - `GetCloudFrontDistributionDescription` (`:117`) and `CloudFrontDistributionDescription` (`:108`): GetDistribution + ListTagsForResource.
  - `WebACLName` (`:178`) is exported: the list renderer and the details renderer use it.
- `internal/dao/cloudfront.go`: `List` / `Describe`, the same shape as `dao.RDS` (`errNoAWSSession` without a session).
- `internal/render/cloudfront.go`: the list renderer; `row.ID` is the distribution ID.
- `internal/render/details/cloudfront.go`: `cloudFrontDistribution`, registered in `details.go:28`. `details/cloudfront_test.go` marshals real SDK `types.Distribution` values, so an SDK field rename fails a test.
- `internal/view/cloudfront.go`: the viewer. `c` → `copyDomainCmd` reads the Domain-Name cell of the selected row (the domain of a distribution never changes, so no API call) and `copyDomainName` copies it through the `writeClipboard` seam of the MQ view.
- Registration: `internal/constants.go:81-86`, `internal/config/alias.go:151`, `internal/model/registry.go:98`, `internal/view/registrar.go:64`, `internal/view/help.go:155`, `internal/render/details/details.go:28`.
- Dependency: `github.com/aws/aws-sdk-go-v2/service/cloudfront v1.67.2`, the release whose go.mod requires core `aws-sdk-go-v2 v1.43.2` (the go.mod version), `configsources v1.4.33`, `endpoints/v2 v2.7.33` and `smithy-go v1.27.5`, all already in go.mod. go.mod gets one line in the direct block, go.sum 2 lines; no other module moved.
- Docs: `README.md:81` (feature line), `docs/README.md:59` (table row) and `docs/README.md:233` (CloudFront section).

## Rulings

- Ruling: the resource is `cloudfront`, with aliases `CLOUDFRONT`, `cf`, `CF`, `cdn`, `CDN`. Why: the service name is the clearest title and flash text; `cf` and `cdn` are what people type. Cost if wrong: change the `declare` line.
- Ruling: CloudFront is always called in `us-east-1` (`cn-northwest-1` for `cn-` regions). A region switch re-lists the same distributions; there is no per-region filter. Why: CloudFront is global and its distributions do not belong to a region. A GovCloud region also gets `us-east-1` and fails with an auth error, because CloudFront is not in GovCloud. Cost if wrong: one function.
- Ruling: `c` copies the CloudFront domain name (not the first alias). Why: the task asked for the distribution domain name, and it always exists. Cost if wrong: read another cell.
- Ruling: the list shows compact `first (+n)` aliases and origins; the full lists are in the details. Why: a distribution can have up to 100 CNAMEs; the table must stay readable.
- Ruling: custom origin header values are left out of the rendered details, but stay in the `j` JSON. Why: they are often a shared secret between CloudFront and the origin; the JSON is the raw API document, the same as for the other views.
- Ruling: the managed cache policy IDs named in the details are only the three documented fixed IDs (CachingOptimized, CachingDisabled, CachingOptimizedForUncompressedObjects); other IDs show as IDs. Cost if wrong: an ID instead of a name.
- Ruling: sort keys are `Shift+I/N/A/O/S/M/T`. None has an app-level Ctrl twin. `TestCloudFrontKeysFreeAtAppLevel` checks this.
- Ruling: no `scripts/e2e` smoke step. Why: LocalStack 3.8.1 community does not serve CloudFront (Pro only), the same ruling as for `:rds` and `:mq`.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "aliases `:cdn` / `:cloudfront` / `:cf`; check they don't clash" | `constants.go:81`, `config/alias.go:151` | `TestCloudFrontAliases`; grep of aliases and `specialCmd`; tmux `:cf`, `:cdn`, `:cloudfront`, `:CF`, `:CDN` against moto_server | all open the CLOUDFRONT list; not defined for GCP; no other resource uses these names |
| Every registration point | constants, alias, registry, registrar, help, details | `TestCloudFrontRegistered`, `TestCloudFrontAliases`; tmux `?` | viewer is `*CloudFront`; DAO and renderer not nil; Help shows `cloudfront  View CloudFront distributions (CDN; aliases cf, cdn)` |
| "Useful columns" (ID, domain, CNAMEs compact, origins compact, status, enabled, price class, HTTP / WAF, last modified) | `aws/cloudfront.go:148`, `render/cloudfront.go:33` | `TestGetCloudFrontDistributions`, `TestCloudFrontRender`, `TestCloudFrontRenderSparse`; tmux | `MKYM4LHMVSK04 hak8mavxingcz.cloudfront.net www.example.com (+1) site-bucket.s3.us-east-1.amazonaws.com (+1) Deployed yes 100 http2and3 site-acl public site 2021-11-27 16:04:26` |
| "Enter/describe shows rendered details (origins, cache behaviors, aliases, viewer certificate, logging, etc.) with `j` toggling JSON" | `view/cloudfront.go:42`, `details/cloudfront.go:21`, `aws/cloudfront.go:117` | `TestRenderCloudFrontDistribution` (SDK-typed, section order), `TestRenderCloudFrontDistributionSparse`, `TestGetCloudFrontDistributionDescription*`, `TestCloudFrontDescribe`; tmux Enter, PageDown, `j` | DISTRIBUTION / ALTERNATE DOMAIN NAMES / VIEWER CERTIFICATE / ORIGINS / CACHE BEHAVIORS / CUSTOM ERROR RESPONSES / RESTRICTIONS / LOGGING / TAGS (team=web); `MKYM4LHMVSK04 <json>` title with the Distribution JSON |
| "global service: API endpoint is us-east-1 regardless of the selected region" | `aws/cloudfront.go:54`, `:64` | `TestCloudFrontRegionPinned` (SigV4 scope of the request for ap-south-1, eu-west-3, us-east-1 → `us-east-1`; cn-north-1 → `cn-northwest-1`), describe requests in `TestGetCloudFrontDistributionDescription` | every request signed for `us-east-1`; removing the override fails the test |
| "decide/record how region switching should behave (still list the same distributions)" | `aws/cloudfront.go:64`; Ruling above; `docs/README.md:241` | tmux: start with `-r ap-south-1`, Tab to Region, select `eu-north-1` | region shows `eu-north-1`, the list is the same 2 distributions |
| "lowercase action key to copy the distribution domain name" | `view/cloudfront.go:57`, `:69` | `TestCopyDomainName` (copied / no domain / no clipboard), `TestCloudFrontCopyNoSelection`, `TestNewCloudFront`; tmux `c` on `DVNFTUIECJIQB`, then `xclip -o -selection clipboard` | `😎 Domain name copied: syabaqfdd40q8.cloudfront.net`; clipboard holds `syabaqfdd40q8.cloudfront.net` |
| "Paginate (Marker/NextMarker)" | `aws/cloudfront.go:72` | `TestGetCloudFrontDistributions` (2 pages, `Marker=E1ABC`, `MaxItems=100`), `TestGetCloudFrontDistributionsStops`, `TestGetCloudFrontDistributionsPageFails` | all pages read; stops on `IsTruncated=false` and on a stuck marker; a failed page → `nil, err` |
| "guard nil pointer fields" | `aws/cloudfront.go:148`; `details/cloudfront.go` | `E2BARE` summary in `TestGetCloudFrontDistributions`, `TestCloudFrontRenderSparse`, `TestRenderCloudFrontDistributionSparse` | empty fields, no panic, optional sections left out |
| Key collisions (tcell Shift == Ctrl) | `view/cloudfront.go:27` | `TestCloudFrontKeysFreeAtAppLevel`; tmux `I N A O S M T` | sort arrow on each column (`Aliases↑`, `Origins↑`, `Domain-Name↑`, `Comment↑`, `Last-Modified↑`); app did not quit |
| List failure flashed | `browser.go` (existing), `dao/cloudfront.go:22` | `TestCloudFrontListFailureFlashed`, `TestCloudFrontListFails` (LocalStack-style 501) | `Listing cloudfront failed: …` |
| SDK version matches core v1.43.2, no other module moved | `go.mod:24`, `go.sum` | `curl proxy.golang.org/.../cloudfront/@v/v1.67.2.mod`; `git diff go.mod go.sum` | requires `aws-sdk-go-v2 v1.43.2`; 1 go.mod line, 2 go.sum lines |
| zerolog only | `aws/cloudfront.go` | code read | `log.Info` / `log.Warn` only; no fmt.Print |
| Test strength | — | mutations in `aws/cloudfront.go`: no region override; one page only; no stuck-marker guard; `IsTruncated` ignored; no `Aliases` nil check | each made a test fail (the stuck-marker mutation hangs the test until `-timeout`) |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (new files, LF-stripped touched files); `make build` | all ok; `grep -ci panic .e2e/cloudlens.log` = 0; `:vpc` still opens |
| Review fix F1 (VPC origin timeouts) | `details/cloudfront.go:187-189` | `TestRenderCloudFrontDistributionSparse` (VPC origin `vo_1`: `Read timeout 45 s`, `Keep-alive timeout 15 s`); full `go test ./...`, `go vet`, `make build` re-run; tmux `:cdn` list + Enter against moto_server after the rebuild | test fails on the old code, passes now; list and details shown, no panic |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available here; LocalStack 3.8.1 community does not serve CloudFront in any case |
| golangci-lint | — | NOT VERIFIED | not installed |
| Real AWS account | — | NOT VERIFIED | moto_server and httptest stubs only. moto ignores some config fields (for example OAC IDs, functions); those rows were checked with SDK-typed unit tests only. The China-partition endpoint was checked only by the signing region of a stub request |

## Review

- Level: medium. One fresh independent reviewer (the default host subagent on the session model; no reviewer target configured) ran the two-pass protocol on a saved LF diff of this task. Pass 2 used `_bmad-output/cdn-cloudfront-intent.md` as the intent.
- Its `Checked:` list covers every assigned file, the callers (browser, describe path, command, app region switch, MQ copy seam, details helpers, select_table), tcell v2.13.10 `key.go`, the cloudfront SDK v1.67.2 source (types, endpoint rules, legacy resolver path), AGENTS.md and CONTRIBUTING.md. Nothing was unreadable.
- Verdict: no blocking defects. Notes:
  - F1 (low, confirmed, fixed): the details page read the origin read and keep-alive timeouts only from the custom and S3 configs, so a VPC origin's `VpcOriginConfig.OriginReadTimeout` / `OriginKeepaliveTimeout` were not shown. Both now fall back to `VpcOriginConfig`; the VPC origin case in `TestRenderCloudFrontDistributionSparse` fails on the old code.
  - N1 (not changed): custom origin header values stay in the `j` JSON. This is the recorded ruling: the JSON is the raw API document, as in every other view; the docs scope the omission to the details page.
  - N2 (recorded): AGENTS.md says every AWS view must work against LocalStack; CloudFront is Pro-only in LocalStack 3.8.1, so `--localstack` community shows the failure flash. This is the same exception as `:mq` and `:rds`.
  - Not verifiable here: a real AWS account and the aws-cn partition, `make e2e-smoke`, golangci-lint (see the NOT VERIFIED rows).
