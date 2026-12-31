package backendapp

import (
	"testing"

	userdto "github.com/kandev/kandev/internal/user/dto"
)

// @covers AC-UI-PORTABLE-DISPLAY-003.1
func TestUserLocalePrefersTheSavedLanguage(t *testing.T) {
	boot := func(locale string) map[string]any {
		return map[string]any{"userSettings": mapUserSettingsState(userdto.UserSettingsResponse{
			Settings: userdto.UserSettingsDTO{Locale: locale},
		}, "")}
	}
	for name, tc := range map[string]struct {
		state map[string]any
		want  string
	}{
		"saved":       {boot("fr"), "fr"},
		"not chosen":  {boot(""), "ja"},
		"unsupported": {boot("xx"), "ja"},
		"signed out":  {map[string]any{}, "ja"},
	} {
		t.Run(name, func(t *testing.T) {
			if got := userLocale(tc.state, "ja"); got != tc.want {
				t.Fatalf("userLocale = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestMapUserSettingsStateIncludesTheme(t *testing.T) {
	state := mapUserSettingsState(userdto.UserSettingsResponse{
		Settings: userdto.UserSettingsDTO{Theme: "dark"},
	}, "")
	if state["theme"] != "dark" {
		t.Fatalf("theme = %#v, want dark", state["theme"])
	}
	if empty := mapUserSettingsState(userdto.UserSettingsResponse{}, ""); empty["theme"] != nil {
		t.Fatalf("theme without a choice = %#v, want nil", empty["theme"])
	}
}
