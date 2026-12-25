---
title: "Amazon MQ broker view with web console URL"
ticket: ""
source: "TASKS-4-TODAY.md item 3"
status: built
interactive: false
review: "medium"
baseline_revision: "a899620"
---

# Amazon MQ broker view with web console URL

## Behavior

- New AWS view `:mq`. The aliases `MQ`, `amazonmq` and `broker` open the same view. The view lists the Amazon MQ brokers of the region. Columns:
  - Broker-Id
  - Name
  - Engine: `ActiveMQ 5.18` or `RabbitMQ 3.13`
  - Deployment-Mode
  - State
  - Instance-Type
  - Created: local time, `2006-01-02 15:04:05`, so a text sort is a time sort
  - Console-URL: one URL per broker instance, separated by a space. An active/standby broker has two. The cell is empty while the broker is being created.
- Keys:

  | Key | Action |
  |---|---|
  | `c` | **Copy Console URL**: copies the URL and shows it in the status bar (details below) |
  | Enter | describe the broker |
  | `Shift+I` | sort by Broker-Id |
  | `Shift+N` | sort by Name |
  | `Shift+G` | sort by Engine |
  | `Shift+M` | sort by Deployment-Mode |
  | `Shift+S` | sort by State |
  | `Shift+T` | sort by Created |
  | Esc | back |

  The shared keys also work: `/` filter, `z` CSV, `?` help. `:mq` is listed in Help → SERVICES.
- `c` (**Copy Console URL**) works as follows:
  1. It calls DescribeBroker for the selected broker, off the UI goroutine. The list is loaded only once, so a broker that was still being created then may have a URL now.
  2. It copies the first console URL to the clipboard.
  3. It shows `Console URL copied: <url>` in the status bar, so the user can also read the URL there. For an active/standby broker the message adds `; other instance: <url2>`.
  - Error cases:
    - The broker has no URL yet: a warning (`Broker <id> has no web console URL yet (is it running?)`).
    - DescribeBroker fails: an error flash.
    - The clipboard is not available: an error flash that still contains the URL.
  - With no row selected, `c` does nothing.
- Enter opens the describe view. It opens in rendered details mode; `j` shows the JSON. The `mq` details renderer shows these sections, in this order:
  - **WEB CONSOLE**:
    - The URL, or `URL (instance 1/2)` for an active/standby broker, with the note that only the active instance serves the console. `(no console URL yet: the broker is <state>)` when there is no URL.
    - `Sign in`: an ActiveMQ user with console access, or the RabbitMQ admin user set at creation.
    - `Password   set at creation or on update; not retrievable from AWS`.
  - **BROKER**: ID, name, state, engine and version (with any pending version), deployment mode, instance type (with any pending type), storage, authentication, auto minor upgrade, maintenance window, created, encryption (AWS owned key / AWS managed KMS key / `KMS key <id>`), configuration and revision, logs, data replication, ARN.
  - **ACTIONS REQUIRED**: only when there are any.
  - **NETWORK**: publicly accessible, subnets, security groups (with any pending groups). The section is left out when all of these are empty.
  - **BROKER INSTANCES (n)**: the console URL, IP address and endpoints of each instance, one endpoint per line.
  - **USERS (n)**:
    - A table with Username, Console access (yes/no, or `?` when DescribeUser failed), Groups, Replication user and Pending change.
    - A note line for each user whose details failed.
    - The note `Passwords are set when a user is created or updated; Amazon MQ cannot return them.`
    - For a RabbitMQ broker with no API users: `(none: RabbitMQ users are managed in the RabbitMQ web console, not through the Amazon MQ API)`.
  - **TAGS (n)**: Amazon MQ tags are a map; they are sorted by key.
- JSON (`j`, and Copy Json `c` in the describe view) is the DescribeBroker output:
  - `ResultMetadata` is left out.
  - `Users` holds `aws.MQUser` entries. For ActiveMQ these add `ConsoleAccess`, `Groups`, `ReplicationUser` and `DetailsError` from DescribeUser. The JSON never contains a password, because AWS returns none.
- A failed list, for example Amazon MQ on LocalStack 3.8.1 community (a Pro-only service, 501 `InternalFailure`), shows `Listing mq failed: <error>` in the status bar. The view stays empty, and nothing panics.
  - This is done in `Browser.Start`, so it applies to every list view. Before, a list error left a silent empty view.
  - Changing profile, region, project or zone now shows `Refreshing <view>...` before the view reloads. Before, it showed after the reload, so a reload error was hidden at once.

## Design

- `internal/aws/mq.go`:
  - `GetMQBrokers` (`:48`):
    - Reads all ListBrokers pages (paginator, MaxResults 100). Any page error returns `nil, err`.
    - Then calls DescribeBroker for each broker, with at most `mqWorkers = 5` calls at a time (`forEachBounded`, `:188`). The engine version and console URLs come from these calls.
    - A failed DescribeBroker keeps the row, with an empty version and URL.
  - `GetMQConsoleURLs` (`:92`): for `c`.
  - `GetMQBrokerDescription` (`:124`):
    - Wraps DescribeBroker as `MQBrokerDescription` (`:115`). Its depth-0 `ResultMetadata *struct{}` (omitempty) and `Users []MQUser` hide the embedded fields of the same name.
    - For ActiveMQ (`EqualFold`, `:143`) it calls DescribeUser for each user: at most 5 calls at a time and at most `mqMaxUserDetails = 50` users. Users past 50 get `DetailsError`.
  - All pointer fields are read with `aws.ToString`, or are nil-checked.
- `internal/dao/mq.go`: `List` and `Describe` return `no AWS session in context` instead of calling AWS with an empty config, and pass API errors through.
- `internal/render/mq.go`: the list renderer. `row.ID` is the broker ID.
- `internal/render/details/mq.go`: `mqBroker`, registered in `details.go:25`.
- `internal/view/mq.go`: the viewer.
  - `writeClipboard` and `mqConsoleURLs` are package variables, so tests can replace them.
  - `copyConsoleURL` (`:90`) builds the flash message and does the copy. It runs on the UI goroutine through `QueueUpdateDraw`.
- Registration: `internal/constants.go:69` (`LowercaseMQ`, `UppercaseMQ`, `LowercaseAmazonMQ`, `LowercaseMQBroker`), `internal/config/alias.go:148`, `internal/model/registry.go:86`, `internal/view/registrar.go:55`, `internal/view/help.go:143`.
- `internal/view/browser.go:62`: flashes the list error. `internal/view/app.go:457`, `:466`, `:475`: the "Refreshing" flash now comes before `gotoResource`.
- Dependency: `github.com/aws/aws-sdk-go-v2/service/mq v1.39.2`. This is the release built against core `aws-sdk-go-v2 v1.43.2`, the version in go.mod, so no other module moved.
  - `go mod tidy` also wanted to drop `// indirect` from `feature/ec2/imds`, which was already out of date. That line was put back, so the go.mod diff is only the mq line, plus 2 go.sum lines.

## Rulings

- Ruling: the list makes one DescribeBroker per broker, at most 5 at a time, on each list load.
  - Why: ListBrokers returns neither the console URL nor the engine version, and the task asks for both columns.
  - Why it is acceptable: the table model loads only when the view opens (its updater is commented out). The default Amazon MQ quota is 50 brokers per region.
  - Cost if wrong: slower `:mq` in accounts with many brokers. The fix is to drop the two columns and keep `c`.
- Ruling: `c` describes the broker again instead of reading the URL from the row. Why: the list is not refreshed, so a broker that has become RUNNING since the list loaded has a URL only in a fresh describe. Cost: one API call for each key press.
- Ruling: `c` copies the first URL and shows the others in the message. Why: the API does not say which instance is active, and only one paste target is useful. Cost if wrong: the user pastes the standby URL. The message and the details page show both URLs.
- Ruling: console URLs are not built from the broker ID. Why: the format differs between engines, partitions, private brokers and LocalStack.
- Ruling: there is no separate users drill-down view. The details page has the USERS table. Why: a new view needs a new constant, alias, DAO, renderer and viewer for data that is already on the details page. Cost: none found.
- Ruling: DescribeUser runs only for ActiveMQ, and for at most 50 users per describe. Why: RabbitMQ users are not in the Amazon MQ API; ActiveMQ allows up to 250 users, and the describe view refreshes every 5 s when auto-refresh is on.
- Ruling: the password is never shown. The page says it is set at creation or on update and cannot be read from AWS. Why: the API does not return passwords.
- Ruling: list errors are flashed for every view (`Browser.Start`), not only MQ. Why: the error reaches only `Browser.Start` (the model drops it there). A view-local fix would need a second list call. Cost: other views that fail to list now show an error instead of a silent empty table.
- Ruling: `Shift+C` / `Shift+E` / `Shift+W` / `Shift+R` / `Shift+U` / `Shift+Q` / `Shift+D` / `Shift+P` are not used. Why: in tcell v2.13 these equal Ctrl-letter bindings, and `C` would quit the app. `TestMQKeysFreeAtAppLevel` checks this.
- Ruling: no MQ step in `scripts/e2e/seed.sh` / `smoke.sh`. Why: LocalStack 3.8.1 community does not serve Amazon MQ, and `make e2e-smoke` cannot run here (no Docker). An unverified assertion could break the suite.

## Verification & AC Proof

| ID | Implementation (file:line) | Executed Test / Command | Observed Result |
|---|---|---|---|
| "new resource type for Amazon MQ" (all registration points) | `constants.go:69`, `alias.go:148`, `registry.go:86`, `registrar.go:55`, `help.go:143`, `details.go:25` | `TestMQAliases`, `TestNewMQ`; tmux `:mq`, `:broker`, `:amazonmq`, `:MQ` against moto_server | the list appears for each alias; `mq` is not defined for GCP |
| "view mq web console url" in the list | `aws/mq.go:48`, `render/mq.go:30` | `TestGetMQBrokers` (2 pages, nextToken, a DescribeBroker failure), `TestGetMQBrokersSparseSummary`, `TestMQRender*`; tmux | `883f8e orders ActiveMQ 5.18 ACTIVE_STANDBY_MULTI_AZ RUNNING mq.m5.large … https://…:8162 https://…:8162`; RabbitMQ row with 1 URL |
| "copy and paste it on browser" (`c`) | `view/mq.go:66`, `:90` | `TestCopyConsoleURL` (5 cases, clipboard stubbed), `TestMQCopyNoSelection`; tmux `c` | status bar: `😎 Console URL copied: https://0000.mq.us-east-1.amazonaws.com:8162; other instance: …` |
| "login using username and password" (users and password note) | `details/mq.go:131`; `aws/mq.go:124` | `TestRenderMQBroker`, `TestRenderMQBrokerCases`, `TestGetMQBrokerDescriptionActiveMQ` / `MixedCaseEngine` / `RabbitMQ` / `CapsUserDetails`; tmux Enter | `USERS (2)`: admin yes admins, app no; password note shown; no password in the JSON |
| Details: console URL first, endpoints, engine, deployment, network, tags | `details/mq.go:15` | `TestRenderMQBroker`, `TestRenderMQBrokerSingleInstance`; tmux Enter, `j`, `/consoleaccess` | WEB CONSOLE first; 5 endpoints per instance; JSON title `883f8e <json> </consoleaccess> [1/2]`; no `ResultMetadata` |
| No N+1 without a bound | `aws/mq.go:188` | `TestGetMQBrokersBoundsDescribeCalls` (12 brokers, 20 ms stub delay) | at most 5 concurrent calls, more than 1 (the calls overlap) |
| No crash on LocalStack community | `browser.go:62`, `dao/mq.go:25` | `TestGetMQBrokersListFails`, `TestMQListFails`, `TestMQListFailureFlashed`; tmux through a proxy that answers `/v1/brokers` with LocalStack's 501 `InternalFailure` | `😡 Listing mq failed: … InternalFailure: API for service 'mq' not yet implemented or pro feature …`; still shown after a region change; `grep -ci panic .e2e/cloudlens.log` = 0 |
| Nil pointer fields | `aws/mq.go`, `details/mq.go` | `TestGetMQBrokersSparseSummary`, `…Cases/null_and_wrong-typed_fields`, `TestMQNoSession` | no panic; empty cells |
| Key collisions | `view/mq.go:36` | `TestMQKeysFreeAtAppLevel` (mutation: `Shift+E` → fails "Shift-E (Sort Created) is bound at app level") | no MQ key is bound at app level |
| Other views unchanged | — | tmux `:vpc`, `:sqs`, `:ec2`, `:s3` through the proxy | each lists, with the "Viewing …" flash only |
| Docs | `docs/README.md:56`, `:202`; `README.md:81` | `git diff --ignore-cr-at-eol` | table row and Amazon MQ section added |
| No regression | — | `AWS_CONFIG_FILE=/dev/null AWS_SHARED_CREDENTIALS_FILE=/dev/null go test -count=1 ./...`; `go vet ./...`; gofmt (new files, LF copies of CRLF files); `make build` | all packages ok; vet ok; gofmt clean; build ok (all re-run after the review fixes) |
| Test strength | — | mutations in `aws/mq.go`: case-sensitive engine check, unbounded workers, no user cap, keep empty URLs, read only one page, ignore a page error | each made at least one test fail. Removing the empty-ID guard is caught by no test: the SDK rejects an empty BrokerId before sending, so the guard only saves a failed call |
| `make e2e-smoke` (LocalStack) | — | NOT VERIFIED | Docker is not available. LocalStack 3.8.1 community does not serve MQ in any case |
| golangci-lint | — | NOT VERIFIED | not installed. Unchecked `Write`/`Sscanf` returns in the new tests were fixed anyway |
| Real AWS account | — | NOT VERIFIED | moto_server and httptest stubs only. Real console URLs, the RabbitMQ `Users` content and the `EngineType` casing come from the API docs, not from a live call |

## Review

- Level: medium. One fresh independent reviewer (default host subagent on the session model; no reviewer target configured) ran the two-pass protocol on a saved diff of this task's files.
- Its `Checked:` list covered every assigned file and caller. It did not open `CONTRIBUTING.md` or `ui/select_table.go`, and read only the function list of `details/aws.go`. These were context files, not changed files.
- Verdict: no high findings.
- F1 (medium, policy): AGENTS.md says that every AWS view must work against LocalStack, but Amazon MQ is Pro-only in 3.8.1. The view fails gracefully: it flashes the error and does not crash. Not changed here, because it is a policy decision for the user:
  - record the exception in AGENTS.md, and
  - optionally add `check mq mq "Listing mq failed"` to `smoke.sh` once it can run.
- F2 (low, confirmed, fixed): the ActiveMQ check was case-sensitive, and the API has returned `ActiveMQ`. Now `EqualFold` (`aws/mq.go:143`). `TestGetMQBrokerDescriptionMixedCaseEngine` fails on the old code.
- F3 (low, confirmed, fixed): on a profile, region, project or zone change, the "Refreshing" flash overwrote the new list-failure flash. The flash now comes first (`app.go:457`, `:466`, `:475`). Checked in tmux: after a region switch the error stays.
- F4 (low, fixed): errcheck in the new tests now uses `_, _ =`.

## Follow-ups (not done)

- F1 above: AGENTS.md exception and the optional smoke step.
- Seen but not touched: `Shift+C` "Sort Created" in the SQS view (`internal/view/sqs.go`) equals the app-level `Ctrl+C` Quit binding in tcell v2.13, so pressing `C` there probably quits cloudlens instead of sorting. Not reproduced.
- The open follow-ups in `rendered-details-result.md` still apply.
