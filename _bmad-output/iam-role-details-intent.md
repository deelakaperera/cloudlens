# Task B (TASKS-4-TODAY.md #1): role metadata and role details
Read iam-batch-shared.md first. Reuse Task A's helpers.
- `d` in `:iam:r`, from the list or from the Enter page, shows role details (metadata), equal to `aws iam get-role --role-name X`: name, ID, ARN, path, description, created, max session duration, last used (time, region), permissions boundary, tags, trust policy.
- Enter shows what the role allows: attached managed policies with the statements of their default version, and inline policies with their statements. Bound any N+1 concurrency.
- Also paginate the role list (GetIamRoles reads only the first page today).
