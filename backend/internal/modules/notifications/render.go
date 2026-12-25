package notifications

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"

	"instantevent/internal/platform/mailer"
)

//go:embed layout.html
var layoutHTML string

//go:embed texts.json
var textsJSON []byte

//go:embed labels.json
var labelsJSON []byte

type text struct {
	Subject string `json:"subject"`
	Title   string `json:"title"`
	Body    string `json:"body"`
	Action  string `json:"action"`
	Note    string `json:"note"`
}

// Renderer builds localized emails. All texts are in texts.json.
type Renderer struct {
	appURL string
	layout *template.Template
	texts  map[string]map[Template]text
	labels map[string]map[string]string
}

func NewRenderer(appURL string) (*Renderer, error) {
	layout, err := template.New("layout").Parse(layoutHTML)
	if err != nil {
		return nil, fmt.Errorf("parse email layout: %w", err)
	}
	r := &Renderer{appURL: appURL, layout: layout}
	if err := json.Unmarshal(textsJSON, &r.texts); err != nil {
		return nil, fmt.Errorf("parse email texts: %w", err)
	}
	if err := json.Unmarshal(labelsJSON, &r.labels); err != nil {
		return nil, fmt.Errorf("parse email labels: %w", err)
	}
	return r, nil
}

func (r *Renderer) Render(e Email) (mailer.Message, error) {
	texts, ok := r.texts[e.Locale]
	if !ok {
		return mailer.Message{}, fmt.Errorf("unknown locale %q", e.Locale)
	}
	t, ok := texts[e.Template]
	if !ok {
		return mailer.Message{}, fmt.Errorf("unknown template %q", e.Template)
	}
	var pairs []string
	for k, v := range e.Data {
		pairs = append(pairs, "{"+k+"}", v)
	}
	fill := strings.NewReplacer(pairs...).Replace
	link := r.appURL + e.Path
	dir, align := "ltr", "left"
	if e.Locale == "ar" {
		dir, align = "rtl", "right"
	}
	var details []Detail
	var facts strings.Builder
	for _, d := range e.Details {
		if d.Value != "" {
			d.Label = r.labels[e.Locale][d.Label]
			details = append(details, d)
			fmt.Fprintf(&facts, "%s: %s\n", d.Label, d.Value)
		}
	}
	msg := mailer.Message{To: e.To, Subject: fill(t.Subject)}
	for _, p := range e.Pictures {
		msg.Images = append(msg.Images, mailer.Image{ID: p.ID, PNG: p.PNG})
	}
	view := map[string]any{
		"Details": details, "Pictures": e.Pictures,
		"Lang": e.Locale, "Dir": dir, "Align": align, "Link": link, "Action": t.Action,
		"Title": fill(t.Title), "Body": fill(t.Body), "Note": fill(t.Note),
	}
	var html bytes.Buffer
	if err := r.layout.Execute(&html, view); err != nil {
		return mailer.Message{}, fmt.Errorf("execute layout: %w", err)
	}
	if facts.Len() > 0 {
		facts.WriteByte('\n')
	}
	msg.HTML = html.String()
	msg.Text = fmt.Sprintf("%s\n\n%s\n\n%s%s\n%s\n\n%s\n", view["Title"], view["Body"], facts.String(), t.Action, link, view["Note"])
	return msg, nil
}
