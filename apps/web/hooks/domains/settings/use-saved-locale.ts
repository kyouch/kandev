"use client";

import { useEffect } from "react";
import type { StoreApi } from "zustand";
import { useAppStore, useAppStoreApi } from "@/components/state-provider";
import { activateLocale, i18n, normalizeLocale, type SupportedLocale } from "@/lib/i18n";
import { mapLatestUserSettingsResponse } from "@/lib/ssr/user-settings";
import type { AppState } from "@/lib/state/store";
import { createQueuedUserSettingsSyncWithResponse } from "@/lib/user-settings-sync";

const syncLocale = createQueuedUserSettingsSyncWithResponse<SupportedLocale>((locale) => ({
  locale,
}));

let latestChoice = 0;
/** The language before the first pending choice, or null while no save is pending. */
let previousLocale: SupportedLocale | null = null;

/** Switch the language at once and save it for the user. A failed save switches back. */
async function chooseLocale(store: StoreApi<AppState>, locale: SupportedLocale): Promise<void> {
  const choice = ++latestChoice;
  previousLocale ??= normalizeLocale(i18n.language);
  void activateLocale(locale);
  try {
    const response = await syncLocale(locale);
    const { userSettings, setUserSettings } = store.getState();
    setUserSettings(mapLatestUserSettingsResponse(response, userSettings));
  } finally {
    if (choice === latestChoice) {
      const settled = store.getState().userSettings.locale ?? previousLocale;
      previousLocale = null;
      await activateLocale(settled);
    }
  }
}

/** Follow the language saved on the server, also when another device changes it. */
export function useSavedLocale() {
  const locale = useAppStore((state) => state.userSettings.locale);
  useEffect(() => {
    if (locale && previousLocale === null) void activateLocale(locale);
  }, [locale]);
}

export function useChooseLocale() {
  const store = useAppStoreApi();
  return (locale: SupportedLocale) => chooseLocale(store, locale);
}
