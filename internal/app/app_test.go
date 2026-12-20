package app

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	awsEvent "github.com/aws/aws-lambda-go/events"
	"github.com/slack-go/slack"
)

// newTestApp returns an App whose Slack client posts to a fake server; the
// channel receives the blocks of each posted message.
func newTestApp(t *testing.T) (*App, chan string) {
	t.Helper()
	posts := make(chan string, 10)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			t.Errorf("ParseForm() error = %v", err)
		}
		posts <- r.PostForm.Get("blocks")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true,"channel":"C0","ts":"1.0"}`))
	}))
	t.Cleanup(srv.Close)
	return &App{
		Config:      &Config{SlackChannel: "C0"},
		SlackClient: slack.New("xoxb-test", slack.OptionAPIURL(srv.URL+"/")),
	}, posts
}

func TestProcessIgnoresUnknownEventType(t *testing.T) {
	a, posts := newTestApp(t)

	err := a.Process(awsEvent.CloudWatchEvent{
		DetailType: "Some New State Change",
		Detail:     json.RawMessage(`{}`),
	})
	if err != nil {
		t.Fatalf("Process() error = %v, want nil", err)
	}
	if n := len(posts); n != 0 {
		t.Errorf("Slack posts = %d, want 0", n)
	}
}

func TestProcessReturnsParseErrorForKnownEventType(t *testing.T) {
	a, _ := newTestApp(t)

	err := a.Process(awsEvent.CloudWatchEvent{
		DetailType: "Restore Job State Change",
		Detail:     json.RawMessage(`"not an object"`),
	})
	if err == nil {
		t.Fatal("Process() error = nil, want parse error")
	}
}

func TestProcessFailedRestoreJobShowsStatus(t *testing.T) {
	a, posts := newTestApp(t)

	err := a.Process(awsEvent.CloudWatchEvent{
		DetailType: "Restore Job State Change",
		Detail:     json.RawMessage(`{"resourceType":"EC2","status":"FAILED","statusMessage":"boom"}`),
	})
	if err != nil {
		t.Fatalf("Process() error = %v", err)
	}
	if n := len(posts); n != 1 {
		t.Fatalf("Slack posts = %d, want 1", n)
	}
	if blocks := <-posts; !strings.Contains(blocks, `*State*\nFAILED`) {
		t.Errorf("blocks = %s, want state FAILED", blocks)
	}
}
