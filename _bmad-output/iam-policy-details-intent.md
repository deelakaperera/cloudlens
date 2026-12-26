# Task D (TASKS-4-TODAY.md #3): policy metadata and policy document
Read iam-batch-shared.md first. Builds on Task C's rows and Task B's navigation.
- `d` in `:iam:p`, from the list or from the Enter page, shows policy details (metadata): name, type, ARN, ID, path, description, default version, attachment count, created, updated, tags; for inline: the owner. Show who uses a managed policy (ListEntitiesForPolicy).
- Enter shows the policy document (default version for managed), rendered and as JSON.
- The policy lists reached with Shift+P from users, groups and roles should offer the same Enter and `d`, if they reuse the same describe targets cleanly.
- Shift+P policy lists (GetPoliciesOfRoles, GetPoliciesOfUser, GetPoliciesOfGrp): read every page and return errors, so a failed list is not shown as empty.
- Role Enter page (what it allows): when the role has a permissions boundary, show a short notice naming it, since the boundary can limit what the page lists. If GetRole fails, say the boundary could not be read.
