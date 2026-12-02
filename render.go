package main

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

// Vikunja webhook payload. Only fields used for rendering are decoded.
type payload struct {
	EventName string          `json:"event_name"`
	Time      time.Time       `json:"time"`
	Data      json.RawMessage `json:"data"`
}

type task struct {
	ID         int64     `json:"id"`
	Title      string    `json:"title"`
	Identifier string    `json:"identifier"`
	ProjectID  int64     `json:"project_id"`
	DueDate    time.Time `json:"due_date"`
	Done       bool      `json:"done"`
}

type project struct {
	ID    int64  `json:"id"`
	Title string `json:"title"`
}

type reminder struct {
	Reminder time.Time `json:"reminder"`
}

// task.overdue, task.reminder.fired, and most task.* events.
type taskEvent struct {
	Task     *task     `json:"task"`
	Project  *project  `json:"project"`
	Reminder *reminder `json:"reminder"`
}

// tasks.overdue
type tasksEvent struct {
	Tasks    []*task             `json:"tasks"`
	Projects map[string]*project `json:"projects"`
}

type discordMessage struct {
	Content         string         `json:"content,omitempty"`
	Embeds          []discordEmbed `json:"embeds,omitempty"`
	AllowedMentions map[string]any `json:"allowed_mentions"`
}

type discordEmbed struct {
	Title       string         `json:"title,omitempty"`
	URL         string         `json:"url,omitempty"`
	Description string         `json:"description,omitempty"`
	Color       int            `json:"color,omitempty"`
	Fields      []discordField `json:"fields,omitempty"`
	Timestamp   string         `json:"timestamp,omitempty"`
}

type discordField struct {
	Name   string `json:"name"`
	Value  string `json:"value"`
	Inline bool   `json:"inline"`
}

const (
	colorRed    = 0xE5484D
	colorYellow = 0xF5A524
	colorBlue   = 0x1973FF

	maxTitle       = 256
	maxDescription = 4096
)

func render(p payload, baseURL string) discordMessage {
	msg := discordMessage{AllowedMentions: map[string]any{"parse": []string{}}}

	if p.EventName == "tasks.overdue" {
		var ev tasksEvent
		if err := json.Unmarshal(p.Data, &ev); err == nil && len(ev.Tasks) > 0 {
			msg.Embeds = []discordEmbed{renderTasksOverdue(ev, baseURL, p.Time)}
			return msg
		}
	} else {
		var ev taskEvent
		if err := json.Unmarshal(p.Data, &ev); err == nil && ev.Task != nil {
			msg.Embeds = []discordEmbed{renderTask(p.EventName, ev, baseURL, p.Time)}
			return msg
		}
	}

	msg.Content = fmt.Sprintf("Vikunja event `%s`", p.EventName)
	return msg
}

func renderTask(event string, ev taskEvent, baseURL string, at time.Time) discordEmbed {
	e := discordEmbed{
		Title:     truncate(taskLabel(ev.Task), maxTitle),
		URL:       taskURL(baseURL, ev.Task.ID),
		Timestamp: timestamp(at),
	}

	switch event {
	case "task.overdue":
		e.Description = "**Task overdue**"
		e.Color = colorRed
	case "task.reminder.fired":
		e.Description = "**Reminder**"
		e.Color = colorYellow
	default:
		e.Description = fmt.Sprintf("`%s`", event)
		e.Color = colorBlue
	}

	if ev.Project != nil && ev.Project.Title != "" {
		e.Fields = append(e.Fields, discordField{Name: "Project", Value: ev.Project.Title, Inline: true})
	}
	if !ev.Task.DueDate.IsZero() && ev.Task.DueDate.Year() > 1 {
		e.Fields = append(e.Fields, discordField{Name: "Due", Value: discordTime(ev.Task.DueDate), Inline: true})
	}
	if ev.Reminder != nil && ev.Reminder.Reminder.Year() > 1 {
		e.Fields = append(e.Fields, discordField{Name: "Reminder", Value: discordTime(ev.Reminder.Reminder), Inline: true})
	}
	return e
}

func renderTasksOverdue(ev tasksEvent, baseURL string, at time.Time) discordEmbed {
	tasks := ev.Tasks
	sort.SliceStable(tasks, func(i, j int) bool { return tasks[i].DueDate.Before(tasks[j].DueDate) })

	var b strings.Builder
	for i, t := range tasks {
		line := "- " + mdLink(taskLabel(t), taskURL(baseURL, t.ID))
		if p, ok := ev.Projects[fmt.Sprint(t.ProjectID)]; ok && p != nil && p.Title != "" {
			line += " · " + p.Title
		}
		if t.DueDate.Year() > 1 {
			line += " · due " + discordTime(t.DueDate)
		}
		line += "\n"

		if b.Len()+len(line) > maxDescription-40 {
			fmt.Fprintf(&b, "…and %d more", len(tasks)-i)
			break
		}
		b.WriteString(line)
	}

	return discordEmbed{
		Title:       fmt.Sprintf("%d overdue tasks", len(tasks)),
		Description: strings.TrimRight(b.String(), "\n"),
		Color:       colorRed,
		Timestamp:   timestamp(at),
	}
}

func taskLabel(t *task) string {
	if t.Identifier != "" {
		return t.Identifier + " " + t.Title
	}
	return t.Title
}

func taskURL(baseURL string, id int64) string {
	if baseURL == "" || id == 0 {
		return ""
	}
	return fmt.Sprintf("%s/tasks/%d", baseURL, id)
}

func mdLink(text, url string) string {
	text = strings.NewReplacer("[", "\\[", "]", "\\]").Replace(text)
	if url == "" {
		return text
	}
	return fmt.Sprintf("[%s](%s)", text, url)
}

// discordTime renders a timestamp Discord localizes for each viewer.
func discordTime(t time.Time) string {
	return fmt.Sprintf("<t:%d:f> (<t:%d:R>)", t.Unix(), t.Unix())
}

func timestamp(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
