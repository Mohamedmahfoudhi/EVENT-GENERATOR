package app_test

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"strings"
	"testing"

	"github.com/google/uuid"

	"instantevent/internal/modules/events"
	"instantevent/internal/modules/templates"
	"instantevent/internal/modules/website"
)

func TestSeededTemplatesAreValid(t *testing.T) {
	e := newEnv(t)
	list := decode[[]templates.Template](t, e.user("a@example.tn").want(200, "", "GET", "/templates", nil))
	if len(list) != 6 {
		t.Fatalf("%d templates", len(list))
	}
	for _, tpl := range list {
		if err := tpl.Config.Check(); err != nil {
			t.Errorf("%s: %v", tpl.Key, err)
		}
		if len(tpl.Name) != 3 || len(tpl.Description) != 3 {
			t.Errorf("%s is not translated", tpl.Key)
		}
	}
}

func TestEventsOwnTheirDesign(t *testing.T) {
	e := newEnv(t)
	root, c := e.superAdmin("root@example.tn"), e.user("a@example.tn")
	org := c.createOrg("Org")
	list := decode[[]templates.Template](t, c.want(200, "", "GET", "/templates", nil))
	seminar := list[2]
	in := newEvent("Séminaire")
	in["template_id"] = seminar.ID
	ev := decode[events.Response](t, c.want(201, "", "POST", org+"/events", in))
	in["template_id"] = uuid.NewString()
	c.want(400, "unknown_template", "POST", org+"/events", in)
	page := decode[templates.Page](t, c.want(200, "", "GET", path(ev)+"/page", nil))
	if *page.TemplateID != seminar.ID || page.Config.Theme != seminar.Config.Theme {
		t.Fatalf("got %+v", page)
	}

	// Changing the template does not touch the event.
	change := obj{"key": "seminar", "category": "seminar", "name": obj{"fr": "Séminaire"}, "position": 3, "active": false, "config": seminar.Config}
	cfg := change["config"].(templates.Config)
	cfg.Theme.Primary = "#000000"
	change["config"] = cfg
	c.want(404, "not_found", "PUT", "/admin/templates/"+seminar.ID.String(), change)
	root.want(200, "", "PUT", "/admin/templates/"+seminar.ID.String(), change)
	if p := decode[templates.Page](t, c.want(200, "", "GET", path(ev)+"/page", nil)); p.Config.Theme.Primary == "#000000" {
		t.Error("the page follows its template")
	}
	if n := len(decode[[]templates.Template](t, c.want(200, "", "GET", "/templates", nil))); n != 5 {
		t.Errorf("%d templates are offered", n)
	}

	// A template can be added, with a unique key.
	change["key"], change["active"] = "gala", true
	root.want(201, "", "POST", "/admin/templates", change)
	root.want(409, "template_key_taken", "POST", "/admin/templates", change)
	change["key"] = "Not a key"
	root.want(422, "validation_failed", "POST", "/admin/templates", change)
}

func TestPageDesign(t *testing.T) {
	e := newEnv(t)
	c := e.user("a@example.tn")
	org := c.createOrg("Org")
	ev, other := c.publish(org, "Event"), c.createEvent(org, "Other")
	page := decode[templates.Page](t, c.want(200, "", "GET", path(ev)+"/page", nil))
	var img bytes.Buffer
	_ = png.Encode(&img, image.NewGray(image.Rect(0, 0, 30, 30)))
	photo := decode[events.ImageResponse](t, c.upload("POST", path(ev)+"/images", img.Bytes()))

	cfg := page.Config
	cfg.Sections[1].ImageID = &photo.ID
	cfg.Sections[2].Title = map[string]string{"fr": "<script>alert(1)</script>"}
	cfg.Sections[3].Visible = false
	c.want(200, "", "PUT", path(ev)+"/page", obj{"template_id": page.TemplateID, "config": cfg})
	pub := decode[website.Response](t, e.anonymous().want(200, "", "GET", "/public/events/"+ev.Slug, nil))
	if pub.Images[photo.ID].URL != photo.URL || pub.Page.Sections[3].Visible || pub.Page.Sections[2].Title["fr"] != "<script>alert(1)</script>" {
		t.Errorf("got %+v", pub.Page)
	}
	c.want(400, "unknown_image", "PUT", path(other)+"/page", obj{"config": cfg})

	// Images of the design survive the cleaning.
	e.db.Exec("UPDATE event_images SET created_at = now() - interval '2 days'")
	if n, err := e.events.PurgeUnusedImages(context.Background()); err != nil || n != 0 {
		t.Errorf("purged %d, err %v", n, err)
	}

	raw, _ := json.Marshal(obj{"config": page.Config})
	for name, replace := range map[string][2]string{
		"unknown property": {`"layout":`, `"html":"<b>","layout":`},
		"unknown font":     {`"kufi"`, `"comic"`}, "bad color": {`"#0b57a4"`, `"red"`},
		"css in a color": {`"#0b57a4"`, `"#fff;a:b"`}, "unknown layout": {`"columns"`, `"grid"`},
	} {
		body := strings.Replace(strings.Replace(string(raw), `"readex"`, `"kufi"`, 1), `"#1f3a5f"`, `"#0b57a4"`, 1)
		if bad := strings.Replace(body, replace[0], replace[1], 1); bad == body {
			t.Errorf("%s: the test changes nothing", name)
		} else if got := c.do("PUT", path(ev)+"/page", json.RawMessage(bad)); got.status != 422 && got.status != 400 {
			t.Errorf("%s: %d %s", name, got.status, got.body)
		}
	}
}
