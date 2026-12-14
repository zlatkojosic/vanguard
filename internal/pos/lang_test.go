package pos

import (
	"strings"
	"testing"

	"nts/vanguard/internal/store"
)

func languageItems(s *Session) string {
	s.mu.Lock()
	var u UI
	s.uiLanguage(&u)
	s.mu.Unlock()
	var ids []string
	for _, it := range u.Items {
		ids = append(ids, strings.TrimPrefix(it.ID, "lang:"))
	}
	return strings.Join(ids, ",")
}

func TestLanguagesFollowFulgorConfig(t *testing.T) {
	s, _ := newFakeFulgor(t, map[string]string{
		"/v2/login": `{"err":60,"sessionId":"x","operatorConfig":{"currency":"RSD","languages":["sr-ekav","en"],"operators":{}}}`,
	})
	s.Pref.PutString("language", "hr")
	if _, err := s.rest().Login("1"); err != nil {
		t.Fatal(err)
	}
	s.applySession(map[string]string{"err": "60"})

	if got := languageItems(s); got != "sr-ekav,en" {
		t.Fatalf("offered %q", got)
	}
	if s.Tr.Lang() != "sr-ekav" {
		t.Fatalf("a language that is not allowed must give way to the first one, got %q", s.Tr.Lang())
	}
	if got := s.P("print.price"); got != "Cena" {
		t.Fatalf("ticket wording %q", got)
	}
	s.SetLang("bs")
	if s.Tr.Lang() != "sr-ekav" || s.Pref.GetString("language", "") != "hr" {
		t.Fatalf("a language that is not allowed must be ignored: %q", s.Tr.Lang())
	}
	s.SetLang("en")
	if s.Tr.Lang() != "en" {
		t.Fatalf("allowed choice ignored: %q", s.Tr.Lang())
	}

	// the next start, before any login, keeps the restriction
	next := New(s.Pref)
	if languageItems(next) != "sr-ekav,en" || next.Tr.Lang() != "en" {
		t.Fatalf("restart: %q %q", languageItems(next), next.Tr.Lang())
	}
}

func TestNoConfiguredLanguagesAllowsAll(t *testing.T) {
	s := New(store.NewMemory())
	if s.Tr.Lang() != "bs" {
		t.Fatalf("default %q", s.Tr.Lang())
	}
	if got := languageItems(s); got != "bs,sr,sr-cyrl,sr-ekav,sr-cyrl-ekav,hr,en" {
		t.Fatalf("offered %q", got)
	}
	saved := store.NewMemory()
	saved.PutString("language", "sr-cyrl")
	if got := New(saved).Tr.Lang(); got != "sr-cyrl" {
		t.Fatalf("an existing choice must survive the upgrade, got %q", got)
	}
}
