package utils

import (
	"fmt"
	"strings"

	"github.com/mssola/useragent"
)

func Fingerprint(raw string) string {
	if raw == "" {
		return ""
	}
	ua := useragent.New(raw)
	if ua.Bot() {
		return "bot"
	}

	s := strings.ToLower(fmt.Sprintf(
		"%s|%s|%t",
		firstWord(ua.OS()),
		mustBrowser(ua),
		ua.Mobile(),
	))

	return s
}

func firstWord(s string) string {
	if f := strings.Fields(s); len(f) > 0 {
		return f[0]
	}
	return ""
}

func mustBrowser(ua *useragent.UserAgent) string {
	name, _ := ua.Browser()
	return name
}
