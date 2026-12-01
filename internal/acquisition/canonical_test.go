package acquisition

import (
	"strings"
	"testing"
)

func TestCanonicalJSONMatchesJavaScriptStringRules(t *testing.T) {
	got, err := canonicalJSON(map[string]any{"title": "A&B x<y> \u2028 日本"})
	if err != nil {
		t.Fatalf("canonical: %v", err)
	}
	want := `{"title":"A&B x<y> ` + "\u2028" + ` 日本"}`
	if got != want {
		t.Fatalf("canonical = %q, want %q", got, want)
	}
	if strings.Contains(got, `\u003c`) || strings.Contains(got, `\u0026`) || strings.Contains(got, `\u2028`) {
		t.Fatalf("canonical escaped a character the downloader does not escape: %q", got)
	}
}
