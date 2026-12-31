import { act, cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { StateProvider, useAppStoreApi } from "@/components/state-provider";
import { ApiError } from "@/lib/api/client";
import { updateUserSettings } from "@/lib/api/domains/settings-api";
import { activateLocale, i18n, type SupportedLocale } from "@/lib/i18n";
import { readLocaleCookie } from "@/lib/i18n/cookie";
import { defaultState } from "@/lib/state/default-state";
import type { UserSettingsResponse } from "@/lib/types/http";
import { useChooseLocale, useSavedLocale } from "./use-saved-locale";

vi.mock("@/lib/api/domains/settings-api", () => ({ updateUserSettings: vi.fn() }));

function answer(locale: string, revision: number) {
  return { settings: { locale, revision }, shell_options: [] } as unknown as UserSettingsResponse;
}

function mount(locale: SupportedLocale | null) {
  return renderHook(
    () => {
      useSavedLocale();
      return { choose: useChooseLocale(), store: useAppStoreApi() };
    },
    {
      wrapper: ({ children }) => (
        <StateProvider
          initialState={{
            userSettings: { ...defaultState.userSettings, loaded: true, revision: 1, locale },
          }}
        >
          {children}
        </StateProvider>
      ),
    },
  ).result;
}

describe("saved language", () => {
  beforeEach(async () => {
    vi.mocked(updateUserSettings).mockReset();
    await activateLocale("en");
  });
  afterEach(async () => {
    cleanup();
    await activateLocale("en");
    document.cookie = "kandev_locale=; path=/; max-age=0";
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.1
  it("switches at once and saves the choice", async () => {
    const pending = Promise.withResolvers<UserSettingsResponse>();
    vi.mocked(updateUserSettings).mockReturnValueOnce(pending.promise);
    const result = mount("en");
    const saving = result.current.choose("fr");
    await waitFor(() => expect(i18n.language).toBe("fr"));
    expect(updateUserSettings).toHaveBeenCalledExactlyOnceWith({ locale: "fr" });
    await act(async () => {
      pending.resolve(answer("fr", 2));
      await saving;
    });
    expect(result.current.store.getState().userSettings.locale).toBe("fr");
    expect(i18n.language).toBe("fr");
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.4
  it.each(["en", null] as const)("switches back when the save fails (saved: %s)", async (saved) => {
    vi.mocked(updateUserSettings).mockRejectedValueOnce(new ApiError("blocked", 500, null));
    const result = mount(saved);
    await act(async () => {
      await expect(result.current.choose("fr")).rejects.toThrow("blocked");
    });
    expect(i18n.language).toBe("en");
    expect(readLocaleCookie()).toBe("en");
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.2
  it("follows a language saved in another browser and updates the cookie", async () => {
    const result = mount("en");
    act(() =>
      result.current.store.setState((s) => ({ userSettings: { ...s.userSettings, locale: "ja" } })),
    );
    await waitFor(() => expect(i18n.language).toBe("ja"));
    expect(readLocaleCookie()).toBe("ja");
  });

  it("does not return to an older choice while a newer one is saved", async () => {
    const answers = [
      Promise.withResolvers<UserSettingsResponse>(),
      Promise.withResolvers<UserSettingsResponse>(),
    ];
    vi.mocked(updateUserSettings)
      .mockReturnValueOnce(answers[0].promise)
      .mockReturnValueOnce(answers[1].promise);
    const seen: string[] = [];
    const result = mount("en");
    const first = result.current.choose("fr");
    const second = result.current.choose("ja");
    await waitFor(() => expect(i18n.language).toBe("ja"));
    const record = (language: string) => seen.push(language);
    i18n.on("languageChanged", record);
    await act(async () => {
      answers[0].resolve(answer("fr", 2));
      await first;
    });
    await act(async () => {
      answers[1].resolve(answer("ja", 3));
      await second;
    });
    i18n.off("languageChanged", record);
    expect(seen).toEqual([]);
    expect(i18n.language).toBe("ja");
  });
});
