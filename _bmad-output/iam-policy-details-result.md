---
title: "IAM policy document with Enter, details with d"
ticket: ""
source: "_bmad-output/iam-policy-details-intent.md"
status: built
interactive: false
review: "none"
baseline_revision: "ccc05964a026237db4c6e6d3ff67bf1fde1668ed"
---
# IAM policy details

Commit: `ced44b987d3bf13b677aa7a5504c38e5130b0aad` (feature/search, not pushed).

## Verification & AC Proof

TUI rows were run against moto on port 4605, through a proxy on port 4606 that denied chosen calls.

| ID | Implementation | Executed Test / Command | Observed Result |
|---|---|---|---|
| `d` metadata of a managed policy, from the list and from the Enter page | `GetIAMPolicyDescription` in `internal/aws/iam_policies.go`, `iamPolicy` in `internal/render/details/iam.go` | `TestGetIAMPolicyDescription`, `TestRenderIAMPolicy`, `TestPolicyEnterAndDetails`; TUI | All fields and tags shown; Enter, `d`, Esc, Esc: document, details, document, list |
| `d` of an inline policy: the owner | same | same; TUI on `logs` of `group/devs` | Name, type and owner, although three policies are called `logs` |
| Who uses a managed policy (ListEntitiesForPolicy), paginated | `iamEntitiesForPolicy` | `TestGetIAMPolicyDescription` (two pages, stub); TUI | user app and role app listed |
| Enter: document, rendered and as JSON | `GetIAMPolicyDocument`, `iamPolicyDocument` renderer | `TestGetIAMPolicyDocument`, `TestRenderIAMPolicyDocument`; TUI | Shows v2, the default, not v1; `j` shows the document as a JSON object |
| Shift+P lists of users, groups, roles: same Enter and `d` | `bindPolicyKeys` in `internal/view/iam_policy.go` | `TestPolicyEnterAndDetails`; TUI from all three | Work, Esc returns to the list |
| Shift+P lists: every page, errors returned | `GetPoliciesOf*` in `internal/aws/iam.go`, their DAOs | `TestGetPoliciesOfPrincipals`; TUI with a denied role list | "Listing Role Policy failed: ... AccessDenied" is flashed |
| Role Enter page: boundary notice | `GetIAMRolePermissions`, `iamRolePermissions` renderer | `TestGetIAMRolePermissions*`, `TestRenderIAMRolePermissionsBoundary`; TUI | Names the boundary; says it could not be read when GetRole is denied; nothing for a role without one |
| Failed optional call shown as such | `iamErrorText` | tests above; TUI with denied GetPolicyVersion, GetRolePolicy and ListEntitiesForPolicy | "(... could not be read: AccessDenied: ...)" |
| Repo checks | | `go test -count=1 ./...`, `go vet ./...`, gofmt on LF copies | All pass; `internal/constants.go` was already not gofmt-clean at the baseline |

NOT VERIFIED: real AWS; the "PERMISSIONS BOUNDARY OF" table in the TUI (moto does not report the boundary count; unit tests only); pagination outside the HTTP stub; `golangci-lint`; `make e2e-smoke`.

moto and the proxy are stopped. Nothing was sent to port 4566.

## Rulings
- Ruling: the principals that use a policy as their boundary are a separate table, read only when `PermissionsBoundaryUsageCount` is above 0 - moto, which LocalStack uses, ignores the usage filter and would show the attached principals again - cost if wrong: small. When the count is missing the page says "Boundary uses (not reported)".
- Ruling: `d` on an inline policy makes no API call; it shows the name, type and owner from the row, and says that inline policies have no ARN, ID, versions, dates or tags - cost if wrong: one call.
- Ruling: a document that cannot be read (denied, or the policy was deleted) is reported in the page, not as a failed page - cost if wrong: small.
- Ruling: the Shift+P DAOs now return an error without an AWS session, as the other IAM lists do; before, they went on with an empty config - cost if wrong: small.

## Concern for the user
The Shift+P lists show attached managed policies only (scope kept as asked), and do not say so on screen. A principal with only inline policies gets an empty list. For groups (`d`) and roles (Enter) the inline policies are on another page. Users have no such page: their inline policies are only in `:iam:p`. The docs now say "managed policies".

## Unrelated, not fixed
- `GetUsers` and `GetGroupUsers` in `internal/aws/iam.go` still read only the first page and show a failure as an empty list; `GetUsers` can print to stdout.
