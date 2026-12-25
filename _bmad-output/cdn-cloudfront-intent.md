# Intent: CDN service (TASKS-4-TODAY.md "Add CDN service")

Add an Amazon CloudFront view listing CDN distributions:

- Aliases such as `:cdn` / `:cloudfront` / `:cf` (check they don't clash with existing aliases or commands).
- Useful columns, e.g. distribution ID, domain name (xxx.cloudfront.net), alternate domain names (CNAMEs,
  compact), origins (compact), status, enabled, price class, HTTP version / WAF, last modified.
- Enter/describe shows rendered details (origins, cache behaviors, aliases, viewer certificate, logging, etc.)
  with `j` toggling JSON (existing internal/render/details pattern).
- CloudFront is a global service: the API endpoint is us-east-1 regardless of the selected region. Handle that,
  and decide/record how region switching behaves (it should still list the same distributions).
- Consider a lowercase action key to copy the distribution domain name, following the MQ view's `c` copies
  console URL pattern, if it fits cleanly.
- Paginate (ListDistributions uses Marker/NextMarker), guard nil pointer fields.

Constraints: touch every registration point (constant, alias + alias_test, registry, registrar, help SERVICES,
details registration, dao/render/view files); aws-sdk-go-v2 only, `service/cloudfront` at the release built
against core aws-sdk-go-v2 v1.43.2 (no other module moves); zerolog only, never stdout/stderr; avoid Shift+letter
sort keys whose Ctrl twin is bound (tcell v2.13: Shift+C == Ctrl+C quit), mirror TestRDSKeysFreeAtAppLevel.
Update README.md and docs/README.md. LocalStack 3.8.1 community does not serve CloudFront.
