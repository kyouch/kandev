import { StateProvider, useAppStoreApi } from "@/components/state-provider";
import { getThemeDefinition, listThemes } from "@/lib/api/domains/themes-api";
import { updateUserSettings } from "@/lib/api/domains/settings-api";
import { defaultState } from "@/lib/state/default-state";
import type { UserSettingsResponse } from "@/lib/types/http";
import type { ThemeSelection } from "@/lib/theme/theme-types";
import type { ThemeDefinition } from "@/lib/theme/theme-types";
import {
  act,
  renderHook,
  waitFor,
  cleanup,
  fireEvent,
  render,
  screen,
} from "@testing-library/react";
import { ApiError } from "@/lib/api/client";
import { useEffect } from "react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { AppThemeProvider, useTheme } from "./app-theme";

vi.mock("@/lib/api/domains/settings-api", () => ({ updateUserSettings: vi.fn() }));

/** A server that stores each saved theme under the next revision. */
function acceptThemeSaves() {
  let revision = 1;
  vi.mocked(updateUserSettings).mockImplementation(
    async ({ theme }) =>
      ({
        settings: { theme, revision: ++revision },
        shell_options: [],
      }) as unknown as UserSettingsResponse,
  );
}

function ThemeSettings({
  theme,
  children,
}: {
  theme: ThemeSelection | null;
  children: React.ReactNode;
}) {
  return (
    <StateProvider
      initialState={{
        userSettings: { ...defaultState.userSettings, loaded: true, revision: 1, theme },
      }}
    >
      <AppThemeProvider>{children}</AppThemeProvider>
    </StateProvider>
  );
}

function ThemeProbe() {
  const { theme, savedTheme, previewTheme, setTheme, restoreTheme } = useTheme();
  return (
    <div>
      <span data-testid="current-theme">{theme}</span>
      <span data-testid="saved-theme">{savedTheme}</span>
      <button type="button" onClick={() => previewTheme("light")}>
        Preview light
      </button>
      <button type="button" onClick={() => setTheme("light")}>
        Save light
      </button>
      <button type="button" onClick={restoreTheme}>
        Discard preview
      </button>
    </div>
  );
}

const SAVED_THEME_ID = "saved-theme";
const CURRENT_THEME_ID = "current-theme";

describe("AppThemeProvider settings preview", () => {
  beforeEach(() => {
    window.localStorage.setItem("theme", "dark");
    vi.stubGlobal("matchMedia", () => ({
      matches: false,
      addEventListener: vi.fn(),
      removeEventListener: vi.fn(),
    }));
  });

  afterEach(() => {
    cleanup();
    document.documentElement.className = "";
    window.localStorage.clear();
    vi.mocked(updateUserSettings).mockReset();
    vi.unstubAllGlobals();
  });

  it("applies the initial resolved theme before descendant passive effects", () => {
    const observedRootThemes: string[] = [];

    function InitialThemeProbe() {
      useEffect(() => {
        observedRootThemes.push(document.documentElement.className);
      }, []);
      return null;
    }

    render(
      <AppThemeProvider>
        <InitialThemeProbe />
      </AppThemeProvider>,
    );

    expect(observedRootThemes).toEqual(["dark"]);
  });

  it("previews without saving and restores the saved theme", () => {
    render(
      <ThemeSettings theme="dark">
        <ThemeProbe />
      </ThemeSettings>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Preview light" }));

    expect(screen.getByTestId(CURRENT_THEME_ID).textContent).toBe("light");
    expect(screen.getByTestId(SAVED_THEME_ID).textContent).toBe("dark");
    expect(updateUserSettings).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: "Discard preview" }));
    expect(screen.getByTestId(CURRENT_THEME_ID).textContent).toBe("dark");
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.1
  it("saves a committed theme on the server and copies it to the browser", async () => {
    acceptThemeSaves();
    render(
      <ThemeSettings theme="dark">
        <ThemeProbe />
      </ThemeSettings>,
    );

    fireEvent.click(screen.getByRole("button", { name: "Save light" }));

    expect(screen.getByTestId(SAVED_THEME_ID).textContent).toBe("light");
    await waitFor(() => expect(window.localStorage.getItem("theme")).toBe("light"));
    expect(updateUserSettings).toHaveBeenCalledExactlyOnceWith({ theme: "light" });
  });

  // @covers AC-UI-PORTABLE-DISPLAY-002.2
  it("prefers the server theme over the browser copy", async () => {
    render(
      <ThemeSettings theme="light">
        <ThemeProbe />
      </ThemeSettings>,
    );
    expect(screen.getByTestId(CURRENT_THEME_ID).textContent).toBe("light");
    await waitFor(() => expect(window.localStorage.getItem("theme")).toBe("light"));
  });

  it("keeps the browser theme until the user has a saved one", () => {
    render(
      <ThemeSettings theme={null}>
        <ThemeProbe />
      </ThemeSettings>,
    );
    expect(screen.getByTestId(CURRENT_THEME_ID).textContent).toBe("dark");
    expect(window.localStorage.getItem("theme")).toBe("dark");
  });
});

vi.mock("@/lib/api/domains/themes-api", () => ({
  listThemes: vi.fn(),
  getThemeDefinition: vi.fn(),
}));

const night = "theme:aurora/night";
const definition: ThemeDefinition = {
  schema_version: 1,
  base: "dark",
  ui: { background: "#272822" },
};
async function mountThemes() {
  acceptThemeSaves();
  vi.mocked(listThemes).mockResolvedValue({
    boot_id: "a",
    revision: 1,
    themes: [
      {
        package_id: "aurora",
        package_name: "Aurora",
        key: "night",
        label: "Night",
        base: "dark",
        version: "1",
        digest: "abc",
      },
    ],
  });
  const { result } = renderHook(() => ({ ...useTheme(), store: useAppStoreApi() }), {
    wrapper: ({ children }) => <ThemeSettings theme="dark">{children}</ThemeSettings>,
  });
  await waitFor(() => expect(result.current.themeInventory?.revision).toBe(1));
  return result;
}

/** The theme another browser of the same user just saved. */
function saveElsewhere(
  store: ReturnType<typeof useAppStoreApi>,
  theme: ThemeSelection,
  revision = 50,
) {
  store.setState((s) => ({ userSettings: { ...s.userSettings, theme, revision } }));
}

function resetThemes() {
  cleanup();
  vi.restoreAllMocks();
  vi.mocked(updateUserSettings).mockReset();
  localStorage.clear();
  document.documentElement.removeAttribute("style");
}

describe("palette theme selection", () => {
  afterEach(resetThemes);
  // @covers AC-UI-APP-THEMES-003.2
  it("commits an uncached variant only after loading it", async () => {
    const result = await mountThemes();
    const canFinishOlderSave = result.current.captureThemeSaveGuard();
    expect(canFinishOlderSave()).toBe(true);
    const pending = Promise.withResolvers<ThemeDefinition>();
    vi.mocked(getThemeDefinition).mockReturnValueOnce(pending.promise);
    const selection = result.current.selectTheme(night);
    expect(canFinishOlderSave()).toBe(false);
    expect(updateUserSettings).not.toHaveBeenCalled();
    expect(result.current.theme).toBe("dark");
    await act(async () => {
      pending.resolve(definition);
      await selection;
    });
    expect(result.current.savedTheme).toBe(night);
    expect(localStorage.getItem("theme")).toBe(night);
    expect(result.current.effectiveTheme.digest).toBe("abc");
  });

  // @covers AC-UI-APP-THEMES-003.4
  it.each(["built-in", "preview", "removal", "logout"])(
    "ignores late content after %s",
    async (reason) => {
      const result = await mountThemes();
      const pending = Promise.withResolvers<ThemeDefinition>();
      vi.mocked(getThemeDefinition).mockReturnValueOnce(pending.promise);
      const selection = result.current.selectTheme(night);
      act(() => {
        if (reason === "built-in") result.current.setTheme("light");
        if (reason === "preview") result.current.previewTheme("light");
        if (reason === "removal")
          result.current.store
            .getState()
            .setThemeInventory({ boot_id: "a", revision: 2, themes: [] });
        if (reason === "logout")
          result.current.store.setState((s) => ({ auth: { ...s.auth, authenticated: false } }));
      });
      await act(async () => {
        pending.resolve(definition);
        if (reason === "removal") await expect(selection).rejects.toThrow();
        else await selection;
      });
      expect(result.current.savedTheme).toBe(reason === "built-in" ? "light" : "dark");
      expect(result.current.theme).toBe(
        ["built-in", "preview"].includes(reason) ? "light" : "dark",
      );
      expect(result.current.store.getState().themeDefinitions).toEqual({});
    },
  );
});

describe("theme saved on the server", () => {
  afterEach(resetThemes);

  it("preserves a choice saved in another browser while a variant loads", async () => {
    const result = await mountThemes();
    const pending = Promise.withResolvers<ThemeDefinition>();
    vi.mocked(getThemeDefinition).mockReturnValueOnce(pending.promise);
    const selection = result.current.selectTheme(night);
    act(() => saveElsewhere(result.current.store, "light"));
    await act(async () => {
      pending.resolve(definition);
      await selection;
    });
    expect(updateUserSettings).not.toHaveBeenCalled();
    expect(result.current.savedTheme).toBe("light");
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.4
  it("returns to the previous theme when the server rejects the choice", async () => {
    const result = await mountThemes();
    vi.mocked(getThemeDefinition).mockResolvedValueOnce(definition);
    vi.mocked(updateUserSettings).mockRejectedValueOnce(new ApiError("blocked", 500, null));
    await act(async () => {
      await expect(result.current.selectTheme(night)).rejects.toThrow("blocked");
    });
    expect(result.current.theme).toBe("dark");
    expect(result.current.savedTheme).toBe("dark");
    expect(localStorage.getItem("theme")).toBe("dark");
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.2
  it("follows a theme saved in another browser, but not over a preview", async () => {
    const result = await mountThemes();
    act(() => saveElsewhere(result.current.store, "light"));
    expect(result.current.theme).toBe("light");

    act(() => result.current.previewTheme("system"));
    act(() => saveElsewhere(result.current.store, "dark", 51));
    expect(result.current.theme).toBe("system");
    act(() => result.current.restoreTheme());
    expect(result.current.theme).toBe("dark");
  });

  it("follows other browsers again after its preview was saved", async () => {
    const result = await mountThemes();
    act(() => result.current.previewTheme("light"));
    act(() => saveElsewhere(result.current.store, "light"));
    act(() => saveElsewhere(result.current.store, "dark", 51));
    expect(result.current.theme).toBe("dark");
  });

  it("shows the newest of several quick choices", async () => {
    const result = await mountThemes();
    const answers = [
      Promise.withResolvers<UserSettingsResponse>(),
      Promise.withResolvers<UserSettingsResponse>(),
    ];
    const answer = (theme: string, revision: number) =>
      ({ settings: { theme, revision }, shell_options: [] }) as unknown as UserSettingsResponse;
    vi.mocked(updateUserSettings)
      .mockReturnValueOnce(answers[0].promise)
      .mockReturnValueOnce(answers[1].promise);
    act(() => result.current.setTheme("light"));
    act(() => result.current.setTheme("system"));
    await act(async () => answers[0].resolve(answer("light", 2)));
    expect(result.current.savedTheme).toBe("system");
    await act(async () => answers[1].resolve(answer("system", 3)));
    expect(result.current.savedTheme).toBe("system");
  });
});
