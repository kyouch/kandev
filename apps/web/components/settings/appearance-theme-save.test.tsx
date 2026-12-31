import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, expect, it, vi } from "vitest";
import { StateProvider } from "@/components/state-provider";
import { AppThemeProvider } from "@/components/theme/app-theme";
import { ApiError } from "@/lib/api/client";
import { updateUserSettings } from "@/lib/api/domains/settings-api";
import { defaultState } from "@/lib/state/default-state";
import type { UserSettingsResponse } from "@/lib/types/http";
import { AppearanceSettings } from "./general-settings";
import { SettingsSaveProvider } from "./settings-save-provider";

vi.mock("@/lib/api/domains/settings-api", async (original) => ({
  ...(await original<object>()),
  updateUserSettings: vi.fn(),
}));
vi.mock("@/lib/api/domains/themes-api", () => ({
  listThemes: async () => ({ boot_id: "a", revision: 1, themes: [] }),
  getThemeDefinition: vi.fn(),
}));

beforeEach(() => {
  vi.stubGlobal("matchMedia", () => ({
    matches: false,
    addEventListener: vi.fn(),
    removeEventListener: vi.fn(),
  }));
});
afterEach(() => {
  cleanup();
  localStorage.clear();
  document.documentElement.className = "";
  vi.unstubAllGlobals();
});

// @covers AC-UI-PORTABLE-DISPLAY-001.4
it("keeps the theme draft when saving fails and saves it on the next try", async () => {
  vi.mocked(updateUserSettings).mockRejectedValueOnce(new ApiError("unavailable", 500, null));
  render(
    <StateProvider
      initialState={{
        userSettings: { ...defaultState.userSettings, loaded: true, revision: 1, theme: "dark" },
      }}
    >
      <AppThemeProvider>
        <SettingsSaveProvider>
          <AppearanceSettings />
        </SettingsSaveProvider>
      </AppThemeProvider>
    </StateProvider>,
  );
  const picker = document.getElementById("theme")!;
  const root = document.documentElement;
  fireEvent.keyDown(picker, { key: "ArrowDown" });
  fireEvent.click(await screen.findByRole("option", { name: "Light" }));
  fireEvent.click(screen.getByRole("button", { name: "Save changes" }));

  const retry = await screen.findByRole("button", { name: "Retry save" });
  expect(picker.textContent).toContain("Light");
  expect(picker.getAttribute("data-settings-dirty")).toBe("true");
  expect(root.className).toBe("light");

  vi.mocked(updateUserSettings).mockResolvedValueOnce({
    settings: { theme: "light", revision: 2 },
    shell_options: [],
  } as unknown as UserSettingsResponse);
  fireEvent.click(retry);
  await waitFor(() => expect(picker.getAttribute("data-settings-dirty")).toBe("false"));
  expect(updateUserSettings).toHaveBeenLastCalledWith({ theme: "light" });
  expect(root.className).toBe("light");
});
