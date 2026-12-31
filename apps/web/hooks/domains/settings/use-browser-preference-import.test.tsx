import { cleanup, renderHook, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { StateProvider, useAppStoreApi } from "@/components/state-provider";
import { updateUserSettings } from "@/lib/api/domains/settings-api";
import { defaultState } from "@/lib/state/default-state";
import type { UserSettingsState } from "@/lib/state/slices/settings/types";
import type { UserSettingsResponse } from "@/lib/types/http";
import {
  BROWSER_PREFERENCES_IMPORTED_KEY,
  useBrowserPreferenceImport,
} from "./use-browser-preference-import";

vi.mock("@/lib/api/domains/settings-api", () => ({ updateUserSettings: vi.fn() }));

function mount(settings: Partial<UserSettingsState>) {
  return renderHook(
    () => {
      useBrowserPreferenceImport();
      return useAppStoreApi();
    },
    {
      wrapper: ({ children }) => (
        <StateProvider
          initialState={{
            userSettings: { ...defaultState.userSettings, loaded: true, revision: 1, ...settings },
          }}
        >
          {children}
        </StateProvider>
      ),
    },
  ).result.current;
}

const imported = () => localStorage.getItem(BROWSER_PREFERENCES_IMPORTED_KEY);

describe("useBrowserPreferenceImport", () => {
  beforeEach(() => {
    localStorage.setItem("theme", "dark");
    document.cookie = "kandev_locale=fr; path=/";
    vi.mocked(updateUserSettings).mockReset();
  });
  afterEach(() => {
    cleanup();
    localStorage.clear();
    document.cookie = "kandev_locale=; path=/; max-age=0";
  });

  // @covers AC-UI-PORTABLE-DISPLAY-002.1
  it("offers the browser values once and shows what the server stored", async () => {
    vi.mocked(updateUserSettings).mockResolvedValue({
      settings: { theme: "light", locale: "fr", revision: 2 },
      shell_options: [],
    } as unknown as UserSettingsResponse);

    const store = mount({});
    await waitFor(() => expect(imported()).toBe("1"));
    expect(updateUserSettings).toHaveBeenCalledExactlyOnceWith({
      browser_import: { theme: "dark", locale: "fr" },
    });
    expect(store.getState().userSettings).toMatchObject({ theme: "light", locale: "fr" });

    cleanup();
    mount({});
    expect(updateUserSettings).toHaveBeenCalledOnce();
  });

  // @covers AC-UI-PORTABLE-DISPLAY-002.2
  it("offers only what the user has not saved yet", async () => {
    vi.mocked(updateUserSettings).mockResolvedValue({
      settings: { theme: "light", locale: "fr", revision: 2 },
      shell_options: [],
    } as unknown as UserSettingsResponse);
    mount({ theme: "light" });
    await waitFor(() => expect(imported()).toBe("1"));
    expect(updateUserSettings).toHaveBeenCalledExactlyOnceWith({
      browser_import: { locale: "fr" },
    });
  });

  it("sends nothing when the browser has no valid value", async () => {
    localStorage.setItem("theme", "sepia");
    document.cookie = "kandev_locale=xx; path=/";
    mount({});
    await waitFor(() => expect(imported()).toBe("1"));
    expect(updateUserSettings).not.toHaveBeenCalled();
  });

  it("tries again after a failed import", async () => {
    vi.mocked(updateUserSettings).mockRejectedValue(new Error("offline"));
    mount({});
    await waitFor(() => expect(updateUserSettings).toHaveBeenCalledOnce());
    expect(imported()).toBeNull();
    cleanup();
    mount({});
    await waitFor(() => expect(updateUserSettings).toHaveBeenCalledTimes(2));
  });

  it("waits until the settings are loaded", () => {
    mount({ loaded: false });
    expect(updateUserSettings).not.toHaveBeenCalled();
    expect(imported()).toBeNull();
  });
});
