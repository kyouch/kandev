package service

import (
	"errors"

	"github.com/kandev/kandev/internal/i18n"
	"github.com/kandev/kandev/internal/user/models"
)

// applyDisplayPreferences stores the theme and language. An empty value clears
// the choice. Imported browser values never replace a stored one.
func applyDisplayPreferences(settings *models.UserSettings, req *UpdateUserSettingsRequest) error {
	theme, locale := req.Theme, req.Locale
	if imported := req.BrowserImport; imported != nil {
		if theme == nil && settings.Theme == "" {
			theme = imported.Theme
		}
		if locale == nil && settings.Locale == "" {
			locale = imported.Locale
		}
	}
	if err := setTheme(settings, theme); err != nil {
		return err
	}
	return setLocale(settings, locale)
}

func setTheme(settings *models.UserSettings, value *string) error {
	if value == nil {
		return nil
	}
	if *value != "" && !models.IsValidThemeSelection(*value) {
		return errors.New("theme must be system, light, dark or an installed theme reference")
	}
	settings.Theme = *value
	return nil
}

func setLocale(settings *models.UserSettings, value *string) error {
	if value == nil {
		return nil
	}
	if *value == "" {
		settings.Locale = ""
		return nil
	}
	if !i18n.Supported(*value) {
		return errors.New("locale is not supported")
	}
	settings.Locale = i18n.Normalize(*value)
	return nil
}
