// Package i18n holds text written in several languages.
package i18n

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"strings"
	"unicode/utf8"
)

// Locales are the supported languages, in order of preference for fallbacks.
var Locales = []string{"fr", "ar", "en"}

func Supported(locale string) bool {
	return locale == "en" || locale == "fr" || locale == "ar"
}

// Text maps a locale to a translation. It is stored as JSONB.
type Text map[string]string

// Clean trims translations and removes empty ones.
func (t Text) Clean() Text {
	out := Text{}
	for k, v := range t {
		if v = strings.TrimSpace(v); v != "" {
			out[k] = v
		}
	}
	return out
}

// Valid checks the languages and the length of every translation.
func (t Text) Valid(maxLen int) bool {
	for k, v := range t {
		if !Supported(k) || utf8.RuneCountInString(v) > maxLen {
			return false
		}
	}
	return true
}

// Empty reports whether there is no translation at all.
func (t Text) Empty() bool { return len(t.Clean()) == 0 }

func (t Text) Value() (driver.Value, error) {
	if t == nil {
		return "{}", nil
	}
	b, err := json.Marshal(t)
	return string(b), err
}

func (t *Text) Scan(src any) error {
	var b []byte
	switch v := src.(type) {
	case []byte:
		b = v
	case string:
		b = []byte(v)
	case nil:
		*t = Text{}
		return nil
	default:
		return fmt.Errorf("cannot read localized text from %T", src)
	}
	*t = Text{}
	return json.Unmarshal(b, t)
}

// Pick returns the text in the first language that has one, else in any language.
func (t Text) Pick(locales ...string) string {
	for _, l := range append(locales, Locales...) {
		if t[l] != "" {
			return t[l]
		}
	}
	return ""
}
