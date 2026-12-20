# aws-backup-slack-integration-go

AWS Lambda function that posts AWS Backup failures and changes to a Slack
channel.

## Features

- Alerts on failed backup, copy and restore jobs
- Alerts when someone deletes a recovery point by hand
- Reports changes to backup plans, vaults and Region settings
- Ignores successful and in-progress jobs
- Messages show the state, vault, account, resource and status message
- Needs no AWS permissions beyond writing logs

## How it works

EventBridge invokes the function for each AWS Backup state change event. The
function posts the event to Slack if it matches the table below, and drops it
otherwise.

| Event | Posted when |
| --- | --- |
| `Backup Job State Change` | state is `FAILED`, `ABORTED` or `EXPIRED` |
| `Copy Job State Change` | state is `FAILED` |
| `Restore Job State Change` | status is `FAILED` |
| `Recovery Point State Change` | state is `DELETED` and `deletedBy` is `MANUAL_DELETE` |
| `Backup Plan State Change` | always |
| `Backup Vault State Change` | always |
| `Region Setting State Change` | always |

Any other event type makes the function return an error.

## Usage

1. Create a Slack app from [the manifest](assets/slack/manifest.json), install
   it to your workspace and copy the bot token (`xoxb-...`).
2. Build the function:

   ```sh
   mkdir -p dist
   GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -C cmd/lambda -o ../../dist/bootstrap
   cd dist && zip deployment.zip bootstrap
   ```

3. Create a Lambda function from `dist/deployment.zip` with runtime
   `provided.al2023`, handler `bootstrap` and architecture `x86_64`, and set
   the variables below. Its role needs only `AWSLambdaBasicExecutionRole`.
4. Create an EventBridge rule with this pattern and the function as its target:

   ```json
   {
     "source": ["aws.backup"],
     "detail-type": [
       "Backup Job State Change",
       "Backup Plan State Change",
       "Backup Vault State Change",
       "Copy Job State Change",
       "Recovery Point State Change",
       "Region Setting State Change",
       "Restore Job State Change"
     ]
   }
   ```

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `APP_SLACK_TOKEN` | | Required. Slack bot token. |
| `APP_SLACK_CHANNEL` | | Required. Slack channel ID. |
| `APP_DEBUG_ENABLED` | `false` | Log each event. |

## Development

```sh
go run -C cmd/sample .  # post the events in fixtures/samples.json to Slack
```

The sample runner reads its settings from `.env`; copy `.env.example` to start.

## License

Apache-2.0. See [LICENSE](LICENSE).
