package service

import (
	"context"
	"errors"
	"testing"

	"github.com/kandev/kandev/internal/user/models"
	"github.com/kandev/kandev/internal/user/store"
)

// @covers AC-UI-PORTABLE-DISPLAY-001.1
func TestUpdateUserSettingsStoresAndPublishesDisplayPreferences(t *testing.T) {
	repo := newCASFakeRepo(&models.UserSettings{UserID: store.DefaultUserID})
	eventBus := &recordingEventBus{}
	svc := newCASService(repo, eventBus)

	got, err := svc.UpdateUserSettings(context.Background(), &UpdateUserSettingsRequest{
		Theme: ptr("theme:aurora/night"), Locale: ptr("zh-CN"),
	})
	if err != nil {
		t.Fatalf("UpdateUserSettings: %v", err)
	}
	if got.Theme != "theme:aurora/night" || got.Locale != "zh-cn" {
		t.Fatalf("stored (%q, %q)", got.Theme, got.Locale)
	}
	event, ok := eventBus.publishedEvents[0].Data.(map[string]interface{})
	if !ok || event["theme"] != "theme:aurora/night" || event["locale"] != "zh-cn" {
		t.Fatalf("published %#v", eventBus.publishedEvents[0].Data)
	}

	got, err = svc.UpdateUserSettings(context.Background(), &UpdateUserSettingsRequest{
		Theme: ptr(""), Locale: ptr(""),
	})
	if err != nil {
		t.Fatalf("clear: %v", err)
	}
	if got.Theme != "" || got.Locale != "" {
		t.Fatalf("cleared (%q, %q), want both empty", got.Theme, got.Locale)
	}
}

func TestUpdateUserSettingsRejectsInvalidDisplayPreferences(t *testing.T) {
	for name, req := range map[string]*UpdateUserSettingsRequest{
		"unknown theme":   {Theme: ptr("sepia")},
		"theme with CSS":  {Theme: ptr("theme:a/b;color:red")},
		"unknown locale":  {Locale: ptr("xx")},
		"imported theme":  {BrowserImport: &models.BrowserPreferenceImport{Theme: ptr("sepia")}},
		"imported locale": {BrowserImport: &models.BrowserPreferenceImport{Locale: ptr("xx")}},
	} {
		t.Run(name, func(t *testing.T) {
			repo := newCASFakeRepo(&models.UserSettings{UserID: store.DefaultUserID})
			_, err := newCASService(repo, nil).UpdateUserSettings(context.Background(), req)
			if !errors.Is(err, ErrValidation) {
				t.Fatalf("error = %v, want ErrValidation", err)
			}
			if stored := repo.snapshot(); stored.Theme != "" || stored.Locale != "" {
				t.Fatalf("stored (%q, %q)", stored.Theme, stored.Locale)
			}
		})
	}
}

// @covers AC-UI-PORTABLE-DISPLAY-002.1
// @covers AC-UI-PORTABLE-DISPLAY-002.2
func TestUpdateUserSettingsBrowserImportFillsOnlyMissingValues(t *testing.T) {
	repo := newCASFakeRepo(&models.UserSettings{UserID: store.DefaultUserID, Theme: "light"})
	svc := newCASService(repo, nil)

	got, err := svc.UpdateUserSettings(context.Background(), &UpdateUserSettingsRequest{
		BrowserImport: &models.BrowserPreferenceImport{Theme: ptr("dark"), Locale: ptr("fr")},
	})
	if err != nil {
		t.Fatalf("first import: %v", err)
	}
	if got.Theme != "light" || got.Locale != "fr" {
		t.Fatalf("first import = (%q, %q), want (light, fr)", got.Theme, got.Locale)
	}

	got, err = svc.UpdateUserSettings(context.Background(), &UpdateUserSettingsRequest{
		BrowserImport: &models.BrowserPreferenceImport{Theme: ptr("dark"), Locale: ptr("ja")},
	})
	if err != nil {
		t.Fatalf("second import: %v", err)
	}
	if got.Theme != "light" || got.Locale != "fr" {
		t.Fatalf("second import = (%q, %q), want (light, fr)", got.Theme, got.Locale)
	}
}
