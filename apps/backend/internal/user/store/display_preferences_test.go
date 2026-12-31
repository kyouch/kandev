package store

import "testing"

func TestDisplayPreferencesRoundTrip(t *testing.T) {
	for _, tc := range []struct{ raw, theme, locale string }{
		{`{}`, "", ""},
		{`{"theme":"dark","locale":"fr"}`, "dark", "fr"},
	} {
		settings, err := scanUserSettings(settingsScanner{raw: tc.raw}, DefaultUserID)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := marshalUserSettingsPayload(settings)
		if err != nil {
			t.Fatal(err)
		}
		settings, err = scanUserSettings(settingsScanner{raw: string(raw)}, DefaultUserID)
		if err != nil {
			t.Fatal(err)
		}
		if settings.Theme != tc.theme || settings.Locale != tc.locale {
			t.Errorf("%s: got (%q, %q)", tc.raw, settings.Theme, settings.Locale)
		}
	}
}
