---
status: built
interactive: false
review: medium
baseline_revision: 42e3ff38d3415458d9fdbb4ef2469a879918198f
---
# IAM batch
Integration branch: feature/search. Order: A group details -> B role details -> C policies list -> D policy details (sequential, shared files).

User decision (2026-12-26): roles: Enter = what the role allows, d = metadata. Policies: Enter = policy document, d = metadata. Groups: Enter = users, d = details.
Ruling: BMad workers run with review=none; one medium review runs on the integrated result.

| Item | Status | Commit |
|---|---|---|
| A | built (iam-group-details-result.md) | aa56442 |
| B | built (iam-role-details-result.md) | 1436bd2 |
| C | built (iam-policies-view-result.md) | ccc0596 |
| D | built (iam-policy-details-result.md) | ced44b9 |

Friction: the shared brief named port 4566, which is the user's LocalStack (CloudGoat lab). Worker A seeded devs/ops, alice/bob, managed1 there and reported deleting them. Brief corrected: 4566 is off limits.

Ruling: Task D also adds a permissions-boundary notice to the role Enter page (otherwise it can overstate what the role allows) and paginates the Shift+P policy lists it touches.

## Review
Level: medium, one fresh independent reviewer over 42e3ff3..ced44b9 (default host subagent; no reviewer target configured).
- F1 Medium, confirmed, fix delegated: GetGroupUsers/GetUsers read one page and hide errors.
- F2 Low, confirmed by code trace, NOT fixed (separate decision): Esc back to :iam:p reloads the whole list on the UI goroutine; the role Enter page also reloads. Pattern inherited from other views.
- F3 Low, confirmed, fix delegated: Shift+P hint does not say it lists managed policies only.
- F1, F3 fixed in c43ab63 (iam-review-fixes-result.md).

## Verification & AC Proof
| Requirement | Proof |
|---|---|
| #4 `d` on a group = details, JSON + rendered | iam-group-details-result.md; final TUI smoke in iam-review-fixes-result.md |
| #1 role: Enter = allows, d = metadata | iam-role-details-result.md; final TUI smoke |
| #2 managed + inline policies in one list | iam-policies-view-result.md; final TUI smoke |
| #3 policy: Enter = document, d = metadata | iam-policy-details-result.md; final TUI smoke |
| Unit tests, vet, build on final HEAD | run by the parent |
| Real AWS, LocalStack `make e2e-smoke`, golangci-lint | NOT VERIFIED |
