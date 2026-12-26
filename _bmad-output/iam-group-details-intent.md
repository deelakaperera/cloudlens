# Task A (TASKS-4-TODAY.md #4): `d` on iam:g shows group details
Read iam-batch-shared.md first.
- `d` in `:iam:g` opens the group's details without entering the group. Enter still lists its users.
- Details: name, ID, ARN, path, created; users; attached managed policies (name, ARN); inline policies with their documents.
- JSON + rendered view with `j`. Put the reusable parts (policy document decoding, IAM policy statement rendering, pagination helpers) where the role and policy tasks can reuse them.
