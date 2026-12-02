package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestRenderTaskOverdue(t *testing.T) {
	raw := `{"event_name":"task.overdue","time":"2026-12-02T17:52:00Z","data":{
		"task":{"id":42,"title":"Pay rent","identifier":"HOME-3","project_id":7,"due_date":"2026-12-01T09:00:00Z"},
		"project":{"id":7,"title":"Home"},
		"user":{"id":1,"username":"gray"}}}`
	msg := mustRender(t, raw)

	if len(msg.Embeds) != 1 {
		t.Fatalf("want 1 embed, got %d", len(msg.Embeds))
	}
	e := msg.Embeds[0]
	if e.Title != "HOME-3 Pay rent" || e.URL != "https://v.example/tasks/42" || e.Color != colorRed {
		t.Errorf("unexpected embed: %+v", e)
	}
	if len(e.Fields) != 2 || e.Fields[0].Value != "Home" || !strings.Contains(e.Fields[1].Value, "<t:") {
		t.Errorf("unexpected fields: %+v", e.Fields)
	}
}

func TestRenderReminderNoDueDate(t *testing.T) {
	raw := `{"event_name":"task.reminder.fired","time":"2026-12-02T17:52:00Z","data":{
		"task":{"id":5,"title":"Call mom","due_date":"0001-01-01T00:00:00Z"},
		"project":{"id":1,"title":"Inbox"},
		"reminder":{"reminder":"2026-12-02T17:52:00Z"}}}`
	e := mustRender(t, raw).Embeds[0]

	if e.Color != colorYellow {
		t.Errorf("want yellow, got %x", e.Color)
	}
	for _, f := range e.Fields {
		if f.Name == "Due" {
			t.Errorf("zero due date should be omitted")
		}
	}
}

func TestRenderTasksOverdue(t *testing.T) {
	raw := `{"event_name":"tasks.overdue","time":"2026-12-02T17:52:00Z","data":{
		"tasks":[
			{"id":2,"title":"B","project_id":1,"due_date":"2026-12-02T00:00:00Z"},
			{"id":1,"title":"A [x]","project_id":1,"due_date":"2026-12-01T00:00:00Z"}],
		"projects":{"1":{"id":1,"title":"Inbox"}}}}`
	e := mustRender(t, raw).Embeds[0]

	if e.Title != "2 overdue tasks" {
		t.Errorf("title: %q", e.Title)
	}
	lines := strings.Split(e.Description, "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], `- [A \[x\]](https://v.example/tasks/1) · Inbox`) {
		t.Errorf("description: %q", e.Description)
	}
}

func TestRenderUnknownEvent(t *testing.T) {
	msg := mustRender(t, `{"event_name":"project.created","data":{"project":{"id":1}}}`)
	if msg.Content == "" || len(msg.Embeds) != 0 {
		t.Errorf("want content fallback, got %+v", msg)
	}
}

func TestSignature(t *testing.T) {
	body := []byte(`{"a":1}`)
	// python: hmac.new(b"secret", b'{"a":1}', hashlib.sha256).hexdigest()
	good := "aa9e2e3575f5d7098b6caccd790888c36d5fdb63342a73bada2d6a51747a8494"
	if !validSignature(body, good, "secret") {
		t.Error("valid signature rejected")
	}
	if validSignature(body, good, "other") {
		t.Error("wrong secret accepted")
	}
	if validSignature(body, "", "secret") {
		t.Error("empty signature accepted")
	}
}

func mustRender(t *testing.T, raw string) discordMessage {
	t.Helper()
	var p payload
	if err := json.Unmarshal([]byte(raw), &p); err != nil {
		t.Fatal(err)
	}
	msg := render(p, "https://v.example")
	if _, err := json.Marshal(msg); err != nil {
		t.Fatal(err)
	}
	return msg
}
