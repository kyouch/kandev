package models

import "regexp"

// MaxThemeSelectionBytes bounds a stored theme selection.
const MaxThemeSelectionBytes = 256

const (
	ThemeSystem = "system"
	ThemeLight  = "light"
	ThemeDark   = "dark"
)

var installedThemePattern = regexp.MustCompile(`^theme:[a-z0-9][a-z0-9._-]*/[a-z0-9][a-z0-9-]{0,63}$`)

// BrowserPreferenceImport carries preferences that older web versions kept in
// the browser. Each value is stored only while the user has none for it.
type BrowserPreferenceImport struct {
	Theme  *string `json:"theme,omitempty"`
	Locale *string `json:"locale,omitempty"`
}

// IsValidThemeSelection reports whether value names a built-in scheme or has
// the shape of an installed theme reference. An installed theme can be removed
// at any time, so its existence is not checked.
func IsValidThemeSelection(value string) bool {
	switch value {
	case ThemeSystem, ThemeLight, ThemeDark:
		return true
	default:
		return len(value) <= MaxThemeSelectionBytes && installedThemePattern.MatchString(value)
	}
}
