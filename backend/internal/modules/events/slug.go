package events

import (
	"crypto/rand"
	"regexp"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

const (
	minSlug = 3
	maxSlug = 80
)

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// reservedSlugs could be mistaken for pages of the platform.
var reservedSlugs = map[string]bool{
	"admin": true, "api": true, "new": true, "edit": true, "preview": true, "login": true, "logout": true,
	"register": true, "dashboard": true, "events": true, "event": true, "tickets": true, "booking": true,
	"bookings": true, "settings": true, "account": true, "search": true, "null": true, "undefined": true,
	"instantevent": true, "instant-event": true, "support": true, "help": true,
}

// Letters that Unicode decomposition does not turn into ASCII.
var transliteration = map[rune]string{
	'œ': "oe", 'æ': "ae", 'ß': "ss", 'ø': "o", 'ł': "l", 'đ': "d",
	'ا': "a", 'أ': "a", 'إ': "i", 'آ': "a", 'ٱ': "a", 'ب': "b", 'ت': "t", 'ث': "th", 'ج': "j", 'ح': "h", 'خ': "kh",
	'د': "d", 'ذ': "dh", 'ر': "r", 'ز': "z", 'س': "s", 'ش': "ch", 'ص': "s", 'ض': "dh", 'ط': "t", 'ظ': "dh",
	'ع': "a", 'غ': "gh", 'ف': "f", 'ق': "k", 'ك': "k", 'ل': "l", 'م': "m", 'ن': "n", 'ه': "h", 'و': "ou", 'ي': "i",
	'ى': "a", 'ة': "a", 'ء': "", 'ؤ': "ou", 'ئ': "i", 'پ': "p", 'ڤ': "v", 'ڨ': "g",
	'٠': "0", '١': "1", '٢': "2", '٣': "3", '٤': "4", '٥': "5", '٦': "6", '٧': "7", '٨': "8", '٩': "9",
}

// Slugify makes a readable address from a title in French, English or Arabic.
func Slugify(title string) string {
	var b strings.Builder
	dash := false
	for _, r := range norm.NFC.String(strings.ToLower(title)) {
		part, known := transliteration[r]
		if !known {
			for _, d := range norm.NFD.String(string(r)) {
				if d < unicode.MaxASCII && (unicode.IsLetter(d) || unicode.IsDigit(d)) {
					part += string(d)
				}
			}
		}
		switch {
		case part != "":
			if dash && b.Len() > 0 {
				b.WriteByte('-')
			}
			dash = false
			b.WriteString(part)
		case !known && !unicode.Is(unicode.Mn, r) && r != '\'' && r != '’':
			dash = true
		case r == '\'' || r == '’':
			dash = true
		}
	}
	slug := truncateSlug(b.String(), maxSlug)
	if len(slug) < minSlug || reservedSlugs[slug] {
		slug = strings.Trim("event-"+slug, "-")
	}
	if reservedSlugs[slug] {
		slug += "-" + randomSuffix()
	}
	return slug
}

// truncateSlug cuts between words when it can.
func truncateSlug(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := s[:limit]
	if i := strings.LastIndexByte(cut, '-'); s[limit] != '-' && i > limit/2 {
		cut = cut[:i]
	}
	return strings.Trim(cut, "-")
}

// slugProblem returns "invalid", "reserved" or an empty string.
func slugProblem(slug string) string {
	switch {
	case len(slug) < minSlug || len(slug) > maxSlug || !slugPattern.MatchString(slug):
		return "invalid"
	case reservedSlugs[slug]:
		return "reserved"
	}
	return ""
}

const suffixAlphabet = "abcdefghjkmnpqrstuvwxyz23456789"

func randomSuffix() string {
	b := make([]byte, 5)
	_, _ = rand.Read(b) // never fails, see crypto/rand
	for i := range b {
		b[i] = suffixAlphabet[int(b[i])%len(suffixAlphabet)]
	}
	return string(b)
}

func withSuffix(slug string) string {
	return truncateSlug(slug, maxSlug-6) + "-" + randomSuffix()
}
