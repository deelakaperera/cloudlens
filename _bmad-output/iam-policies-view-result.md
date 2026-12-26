---
title: "IAM policies view (:iam:p)"
ticket: ""
source: "_bmad-output/iam-policies-view-intent.md"
status: built
interactive: false
review: "none"
baseline_revision: "1436bd2ea177e75f4d94566e7c992ee61f8236f3"
---
# IAM policies view

Commit: `ccc05964a026237db4c6e6d3ff67bf1fde1668ed` (feature/search, not pushed).

## For the policy details task

- Row ID = `aws.IAMPolicyKey.String()` (`internal/aws/iam_policies.go`):
  - managed: the ARN, e.g. `arn:aws:iam::aws:policy/service-role/X`
  - inline: `<owner type>/<owner>/<policy name>`, owner type `user`, `group` or `role`, e.g. `role/app/logs`. IAM names cannot hold `/`, so it is unambiguous.
- `aws.ParseIAMPolicyKey(id string) (IAMPolicyKey, error)`: the inverse. `key.Inline()` tells the two apart; then use `key.ARN`, or `key.OwnerType` (constants `IAMOwnerUser/Group/Role`), `key.Owner`, `key.Name`. It has no production caller yet.
- The Shift+P lists hold managed policies only: their row ID can be the bare ARN.
- Registry key: `internal.LowercaseIamPolicy` ("iam:p"), alias `IAM:P`; DAO `dao.IamPolicy`, renderer `render.IamPolicy`, viewer `view.NewIamPolicy`. Use this key for the metadata (`d`). The document (Enter) needs a second key without an alias, as `internal.RolePermissions` has.
- `dao.IamPolicy` has `Init` and `ctx` but no `Describe`: add it with `describeIAM`. `renderers` in `internal/render/details/details.go` has no entry yet.
- Enter and `d` are unbound in the view. Take the ID with `GetRowID`, as `IamRole.selectedRole`; `GetSelectedItem` is the name, which is not unique.
- moto: start it with `MOTO_IAM_LOAD_MANAGED_POLICIES=true`, or AWS managed policies do not exist. It leaves `PolicyName` out of GetAccountAuthorizationDetails policies; the row name comes from the ARN.

## Rulings
- Ruling: one unfiltered, paginated GetAccountAuthorizationDetails, with the "in use" filter applied by us. The API reference and SDK comments do not say which AWS managed policies it returns; the reference's sample response (unfiltered) includes AWS managed ones with AttachmentCount 1. An AWS managed policy is kept when its attachment or boundary count is above 0, or when any user, group or role in the response refers to it. One that is referred to but absent is read with GetPolicy, 8 at a time. Cost if wrong: small.
- Ruling: when that GetPolicy fails, the row stays and Created shows "?". Cost if wrong: small.
- Ruling: a denied or partly failed GetAccountAuthorizationDetails fails the list with a flash message; there is no fallback to ListPolicies. It would give a list that looks complete but is not. Cost if wrong: one fallback path.
- Ruling: Attached-To of a managed policy adds its boundary use, "0 (boundary: 1)", so a boundary-only policy does not look unused. Cost if wrong: one line.

## Verification & AC Proof

| ID | Implementation | Executed Test / Command | Observed Result |
|---|---|---|---|
| `iam:p` / `IAM:P` at every registration point | `internal/constants.go`, `config/alias.go`, `model/registry.go`, `view/registrar.go`, `view/help.go` | `TestIamPolicyRegistered`; TUI | Both commands open the view; it is in the `?` help |
| Customer managed, AWS managed in use, inline | `internal/aws/iam_policies.go` | `TestGetIAMPolicies`; TUI against moto with 1646 policies returned | 8 rows: 2 customer (one unused), 3 AWS (two attached, one boundary-only), 3 inline |
| Pagination | `iamPages` | `TestGetIAMPolicies`, `TestGetIAMPoliciesFails` (stub) | Principals on page 2 count for policies on page 1; a failed page fails the list |
| Columns | `internal/render/iam_policy.go` | `TestIamPolicyRender`; TUI | Policy-Name, Type, Attached-To, Policy-ARN, Created |
| Unique row ID | `IAMPolicyKey` | `TestIAMPolicyKey`; TUI | `logs` on user app, group devs and role app gives three rows |
| Sort keys (Shift+N, Y, A, T) free at app level | `internal/view/iam_policy.go` | `TestNewIamPolicy`; TUI for Y, A and T | Rows are sorted; Created sorts by time |
| Policy referred to but absent from the list | `GetIAMPolicies` | `TestGetIAMPolicies`; TUI with moto without AWS policies | The row is shown, Created "?" |
| Repo checks | | `go test -count=1 ./...`, `go vet ./...`, gofmt on LF copies | All pass |

NOT VERIFIED: real AWS (which AWS managed policies the call returns there); a denied list in the TUI (unit tests only); `golangci-lint`; `make e2e-smoke` (an `iam:p` check was added to `scripts/e2e/smoke.sh` but not run).

moto ran on port 4603 and is stopped. Nothing was sent to port 4566.
