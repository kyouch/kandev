"use client";

import { useEffect } from "react";
import type { StoreApi } from "zustand";
import { useAppStore, useAppStoreApi } from "@/components/state-provider";
import { updateUserSettings } from "@/lib/api/domains/settings-api";
import { isSupportedLocale, normalizeLocale } from "@/lib/i18n";
import { readLocaleCookie } from "@/lib/i18n/cookie";
import { mapLatestUserSettingsResponse } from "@/lib/ssr/user-settings";
import type { AppState } from "@/lib/state/store";
import { isThemeSelection } from "@/lib/theme/theme-resolver";
import type { UserSettingsUpdatePayload } from "@/lib/types/http-user-settings";

/** Set once this browser's own theme and language were offered to the server. */
export const BROWSER_PREFERENCES_IMPORTED_KEY = "kandev.settings.browserPreferencesImported.v1";

function missingPreferences({ theme, locale }: AppState["userSettings"]) {
  const found: NonNullable<UserSettingsUpdatePayload["browser_import"]> = {};
  const browserTheme = window.localStorage.getItem("theme");
  if (!theme && isThemeSelection(browserTheme)) found.theme = browserTheme;
  const browserLocale = readLocaleCookie();
  if (!locale && isSupportedLocale(browserLocale)) found.locale = normalizeLocale(browserLocale);
  return found;
}

/**
 * Older versions kept the theme and language only in the browser. Offer them to
 * the server once. Later copies in this browser can belong to another user, so
 * they are never offered again.
 */
export async function importBrowserPreferences(store: StoreApi<AppState>): Promise<void> {
  if (window.localStorage.getItem(BROWSER_PREFERENCES_IMPORTED_KEY)) return;
  const found = missingPreferences(store.getState().userSettings);
  if (Object.keys(found).length > 0) {
    const response = await updateUserSettings({ browser_import: found });
    const { userSettings, setUserSettings } = store.getState();
    setUserSettings(mapLatestUserSettingsResponse(response, userSettings));
  }
  window.localStorage.setItem(BROWSER_PREFERENCES_IMPORTED_KEY, "1");
}

export function useBrowserPreferenceImport() {
  const store = useAppStoreApi();
  const loaded = useAppStore((state) => state.userSettings.loaded);
  useEffect(() => {
    // A failed import is tried again on the next page load.
    if (loaded) importBrowserPreferences(store).catch(() => undefined);
  }, [loaded, store]);
}
