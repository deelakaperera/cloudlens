---
title: "IAM group details with d"
ticket: ""
source: "_bmad-output/iam-group-details-intent.md"
status: built
interactive: false
review: "none"
baseline_revision: "42e3ff38d3415458d9fdbb4ef2469a879918198f"
---
# IAM group details

Commit: `aa564428827e5b4e9b630fa18237fd0355f43173` (feature/search, not pushed).

## Helpers for the role and policy tasks

`internal/aws/iam_details.go`:
- `iamPages[O, T any](ctx, p iamPager[O], items func(*O) []T) ([]T, error)`: reads every page of any `iam.New...Paginator`. `[]` (not nil) when empty; nil and the error when any page fails.
- `iamPolicyDocument(doc *string) json.RawMessage`: decodes an API policy document for embedding. Plain JSON is kept; `+` stays a plus; non-JSON becomes a JSON string; nil when unset. Use it for trust policies and policy versions too.
- `iamInlinePolicies(names []string, get func(name string) (*string, error)) []iamInlinePolicy`: reads inline documents, at most 8 at a time, order kept. Fields: `PolicyName`, `PolicyDocument`, `PolicyDocumentError`.
- `iamErrorText(err error) string`: `"<code>: <message>"`, `""` for nil; also logs.
- `marshalIAM(v any) (string, error)`: indented JSON without `\u003c` escapes. Needed for policy documents.

`internal/render/details/iam.go`:
- `writePolicyDocument(p *page, indent int, doc any)`: any policy document, trust policies included (Principal, Condition, NotAction, single-object Statement). Unknown elements are kept.
- `writeAttachedPolicies(p *page, doc any)`: reads the keys `AttachedPolicies` / `AttachedPoliciesError` of the describe document.
- `writeInlinePolicies(p *page, doc any)`: reads `InlinePolicies` / `InlinePoliciesError`. A role document that uses the same key names gets both sections for free.

Tests: `iamStub` in `internal/aws/iam_details_test.go` stubs the IAM query API, keyed `"<Action>[|<PolicyName>][|<Marker>]"`. View pattern: `IAMUG.detailsCmd` in `internal/view/iam_user_group.go` (path = row ID through `GetRowID`).

The role renderer still sets `row.ID = ns`: the role task must set the role name there, or `GetRowID` returns "".

## Verification & AC Proof

| ID | Implementation | Executed Test / Command | Observed Result |
|---|---|---|---|
| `d` opens details without entering; Enter still lists users | `internal/view/iam_user_group.go` | `TestIamUserGroupDetails`; TUI against moto | `d` opens the selected group (devs, ops); Esc returns to the list; Enter lists alice and bob; Shift+P lists managed1; `d` is in the header and in `?` help |
| Name, ID, ARN, path, created, users, attached and inline policies with documents | `internal/aws/iam_details.go`, `internal/render/details/iam.go` | `TestGetIAMGroupDescription`, `TestRenderIAMGroup`; TUI | All sections shown; an empty group shows "(none)" |
| JSON and rendered view with `j` | `marshalIAM`, `iamPolicyDocument` | `TestIAMPolicyDocument`; TUI | `j` shows the documents as JSON objects, `a+b` and `c & d` intact |
| Pagination | `iamPages`, `GetUserGroups` | `TestGetIAMGroupDescription`, `TestGetUserGroups` (stub) | Second pages are read |
| Failed optional call shown as such | `iamErrorText` | `TestGetIAMGroupDescriptionPoliciesDenied`; TUI through a proxy that denies one GetGroupPolicy | "(document could not be read: AccessDenied: ...)" |
| Repo checks | | `go test -count=1 ./...`, `go vet ./...`, gofmt on LF copies | All pass |

NOT VERIFIED: real AWS; `golangci-lint` (not installed); `make e2e-smoke`. Pagination was checked only against the HTTP stub.

## Rulings
- Ruling: `GetUserGroups` now paginates and returns its error - it is the list `d` works from and the shared brief requires both - cost if wrong: small signature revert.
- Ruling: GetGroup failing fails the page; only policy calls degrade to an inline error - without it there is no group to show - cost if wrong: small.

## Incident: test data written to the user's LocalStack
Port 4566 was already in use by the user's own LocalStack, which holds a CloudGoat lab. My moto failed to bind, and the first seed created groups `devs` and `ops`, users `alice` and `bob`, and policy `managed1` there. Creation timestamps confirmed they were mine. I deleted exactly those; one group, one user, one policy and one role remain, as before. The evidence above is from a second run against moto on port 4599.
Later tasks: do NOT use port 4566. Use another port and check that `curl -sf localhost:<port>/moto-api/` succeeds before seeding (LocalStack returns 404 there).

## Unrelated, not fixed
- `internal/aws/iam.go`: `GetUsers`, `GetIamRoles`, `GetGroupUsers` and the `GetPoliciesOf*` lists read only the first page and hide errors as an empty view. `GetUsers` and `GetIamRoles` can also print to stdout with `fmt.Println`.
- The Created-Date column of `:iam:g` is always blank, although ListGroups returns the date (the details page shows CreateDate).
