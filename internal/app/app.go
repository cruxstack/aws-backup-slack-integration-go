package app

import (
	"errors"
	"fmt"
	"log"

	awsEvent "github.com/aws/aws-lambda-go/events"
	"github.com/cruxstack/aws-backup-slack-integration-go/internal/events"
	"github.com/slack-go/slack"
)

// ErrUnknownEventType is returned by ParseEvent for event types it does not handle.
var ErrUnknownEventType = errors.New("unknown cloudwatch event type")

// App orchestrates parsing and Slack publishing.
type App struct {
	Config      *Config
	SlackClient *slack.Client
}

// New returns an initialized App.
func New(cfg *Config) *App {
	return &App{
		Config:      cfg,
		SlackClient: slack.New(cfg.SlackToken),
	}
}

// ParseEvent converts raw CloudWatch event into a typed structure.
func (a *App) ParseEvent(e awsEvent.CloudWatchEvent) (events.StateChangeEvent, error) {
	switch e.DetailType {
	case "Backup Job State Change":
		return events.NewBackupJobStateChange(e.Detail)
	case "Backup Plan State Change":
		return events.NewBackupPlanStateChange(e.Detail)
	case "Backup Vault State Change":
		return events.NewBackupVaultStateChange(e.Detail)
	case "Copy Job State Change":
		return events.NewCopyJobStateChange(e.Detail)
	case "Recovery Point State Change":
		return events.NewRecoveryPointStateChange(e.Detail)
	case "Region Setting State Change":
		return events.NewRegionSettingStateChange(e.Detail)
	case "Restore Job State Change":
		return events.NewRestoreJobStateChange(e.Detail)
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnknownEventType, e.DetailType)
	}
}

// Process handles a single CloudWatch event end-to-end.
func (a *App) Process(evt awsEvent.CloudWatchEvent) error {
	sce, err := a.ParseEvent(evt)
	if errors.Is(err, ErrUnknownEventType) {
		log.Printf("ignoring event: %v", err)
		return nil
	}
	if err != nil || !sce.IsAlertable() {
		return err
	}
	m0, m1 := sce.SlackMessage()
	_, _, err = a.SlackClient.PostMessage(a.Config.SlackChannel, m0, m1)
	return err
}
