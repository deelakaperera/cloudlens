# Task C (TASKS-4-TODAY.md #2): new `:iam:p` view listing managed and inline policies in one go
Read iam-batch-shared.md first.
- New resource `iam:p`/`IAM:P` (check alias clashes) at every registration point.
- Prefer one paginated GetAccountAuthorizationDetails call: it returns managed policies and the inline policies of users, groups and roles. Check what the API returns for AWS managed policies. Goal: customer managed + AWS managed that are in use + inline; do not flood the list with every unused AWS managed policy. Record the choice.
- Columns such as: Policy-Name, Type (Customer/AWS/Inline), Attached-To (inline: `role/x`; managed: attachment count), Policy-ARN (empty for inline), Created. The same inline name can exist on several owners: the row ID must be unique and must hold enough to describe the policy in Task D.
