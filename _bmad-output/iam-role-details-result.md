---
title: "IAM role permissions with Enter, details with d"
ticket: ""
source: "_bmad-output/iam-role-details-intent.md"
status: built
interactive: false
review: "none"
baseline_revision: "aa564428827e5b4e9b630fa18237fd0355f43173"
---
# IAM role details

Commit: `1436bd2ea177e75f4d94566e7c992ee61f8236f3` (feature/search, not pushed).

## Helpers for the policy tasks

`internal/view/helpers.go`:
- `describeWithDetails(app *App, resource, detailsResource, path string)`: opens the Enter page (`resource`) with a visible `d` "Details" key that opens `detailsResource` for the same path. Only that one LiveView gets the key; other describe views are unchanged. Pattern: `IamRole.enterCmd` / `detailsCmd` in `internal/view/iam_role.go`.
- `describeResource(app, model, resource, path)`: unchanged; use it for `d` in the list.

`internal/aws/iam_details.go`:
- `iamDefaultPolicyVersion(ctx, client *iam.Client, arn string) (*types.PolicyVersion, error)`: GetPolicy + GetPolicyVersion. `Document` is still encoded: pass it to `iamPolicyDocument`. It does not return the `types.Policy` metadata.
- `iamManagedPolicies(ctx, client, []types.AttachedPolicy) []iamManagedPolicy`: the same for many policies, at most 8 at a time, order kept. Fields: `PolicyName`, `PolicyArn`, `DefaultVersionId`, `PolicyDocument`, `PolicyDocumentError`.
- `iamRole` shows how to replace an encoded document field of an SDK type: embed the type and shadow the field with a `json.RawMessage`.

`internal/dao/iam_role.go`:
- `describeIAM(ctx, path, func(awsV2.Config, string) (string, error)) (string, error)`: session check for `Describe`.
- `IamRolePermissions` shows a second describe target: it embeds the first DAO and overrides `Describe`.

`internal/render/details/iam.go`:
- `writeDescribedPolicy(p *page, indent int, policy any)`: writes `PolicyDocument` of `policy`, or its `PolicyDocumentError`.
- `writeManagedPolicies(p *page, doc any)`: `AttachedPolicies` with ARN, default version and document.

Registry keys: `internal.LowercaseIamRole` ("iam:r") = metadata; `internal.RolePermissions` ("Role Permissions") = the Enter page. The second has an entry in `internal/model/registry.go` and in the `renderers` map of `internal/render/details/details.go`; no alias and no viewer.

Tests: `iamStub` keys now also include `|<PolicyArn>` and `|<VersionId>`, e.g. `GetPolicyVersion|arn:one|v3`. View tests that open several pages must drain `app.Flash().Channel()` (buffer of 3), or they hang.

## Verification & AC Proof

| ID | Implementation | Executed Test / Command | Observed Result |
|---|---|---|---|
| `d` in the list shows metadata equal to get-role | `internal/aws/iam_details.go`, `internal/render/details/iam.go` | `TestGetIAMRoleDescription`, `TestRenderIAMRole`; TUI against moto | All fields shown; the trust policy is a JSON object after `j` |
| `d` on the Enter page; Esc goes back one level | `internal/view/helpers.go` | `TestIamRoleEnterAndDetails`; TUI | Enter, `d`, Esc, Esc: permissions, details, permissions, list. A typed `/logd` search does not trigger `d` |
| Enter shows managed (default version) and inline statements | `GetIAMRolePermissions` | `TestGetIAMRolePermissions`, `TestRenderIAMRolePermissions`; TUI | Shows v2, the default, not v1; a role without policies shows "(none)" |
| N+1 bounded | `iamManagedPolicies`, `iamInlinePolicies` through `eksParallel` | Code reading only | At most 8 at a time |
| Role list paginated | `GetIamRoles` | `TestGetIamRoles`; TUI with 107 roles | moto truncates ListRoles; zz104, the last role seeded, is listed |
| Failed optional call shown as such | `iamErrorText` | `TestGetIAMRolePermissionsEmptyAndDenied`; TUI through a proxy that denies one GetPolicyVersion and one GetRolePolicy | "(document could not be read: AccessDenied: ...)" |
| Shift+P kept | `IamRole.policyCmd` | TUI | Lists the two attached policies |
| Repo checks | | `go test -count=1 ./...`, `go vet ./...`, gofmt on LF copies | All pass; `internal/constants.go` was already not gofmt-clean at the baseline |

NOT VERIFIED: real AWS; last-used data in the TUI (moto has none; covered by unit tests); `golangci-lint`; `make e2e-smoke`.

moto ran on port 4601 with a proxy on 4602. Nothing was sent to port 4566. Both are stopped.

## Rulings
- Ruling: the Enter page does not mention the permissions boundary - the intent lists it under details only - a role with a boundary can allow less than the Enter page shows; cost if wrong: one more GetRole call and a line on the page.
- Ruling: `GetIamRoles` now returns its error - the shared brief requires it, and a failed list was an empty view - cost if wrong: small signature revert.
- Ruling: a failed list call on the Enter page is shown in its section and does not fail the page, even when both fail - cost if wrong: small.

## Unrelated, not fixed
- `GetPoliciesOfRoles` (Shift+P) still reads only the first page and shows a failure as an empty list. The user, group-user and other policy lists do the same (see iam-group-details-result.md).
- `IAMUG.Describe` in `internal/dao/iam_user_group.go` repeats what `describeIAM` does; it could use it.
