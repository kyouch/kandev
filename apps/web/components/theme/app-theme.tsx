"use client";

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useLayoutEffect,
  useMemo,
  useState,
  useRef,
  type ReactNode,
} from "react";

import type {
  ThemeSelection as Theme,
  EffectiveTheme,
  ThemeInventory,
} from "@/lib/theme/theme-types";
import { isThemeSelection, resolveEffectiveTheme } from "@/lib/theme/theme-resolver";
import { applyThemeColors } from "@/lib/theme/theme-dom";
import { useThemeInventory } from "@/hooks/domains/plugins/use-theme-inventory";
import { t } from "@/lib/i18n";
import { toast } from "@/lib/toast/sonner";
import { useOptionalAppStore, useOptionalAppStoreApi } from "@/components/state-provider";
import { mapLatestUserSettingsResponse } from "@/lib/ssr/user-settings";
import { createQueuedUserSettingsSyncWithResponse } from "@/lib/user-settings-sync";

export type ResolvedTheme = "light" | "dark";

type ThemeContextValue = {
  theme: Theme;
  savedTheme: Theme;
  setTheme: (theme: string) => void;
  selectTheme: (theme: Theme) => Promise<void>;
  captureThemeSaveGuard: () => () => boolean;
  previewTheme: (theme: string) => void;
  /** Throws while an installed theme is missing or not loaded. */
  assertThemeReady: (theme: Theme) => void;
  restoreTheme: () => void;
  resolvedTheme: ResolvedTheme;
  systemTheme: ResolvedTheme;
  effectiveTheme: EffectiveTheme;
  themeInventory: ThemeInventory | null;
  themeError: string | null;
  refreshThemes: () => void;
};

type AppThemeProviderProps = {
  children: ReactNode;
  attribute?: "class" | `data-${string}`;
  defaultTheme?: Theme;
  enableSystem?: boolean;
  disableTransitionOnChange?: boolean;
  storageKey?: string;
};

const ThemeContext = createContext<ThemeContextValue | null>(null);

function readStoredTheme(storageKey: string, fallback: Theme): Theme {
  if (typeof window === "undefined") return fallback;
  try {
    const stored = window.localStorage.getItem(storageKey);
    return isThemeSelection(stored) ? stored : fallback;
  } catch {
    return fallback;
  }
}

function getSystemTheme(): ResolvedTheme {
  if (typeof window === "undefined") return "light";
  return window.matchMedia?.("(prefers-color-scheme: dark)").matches ? "dark" : "light";
}

function withDisabledTransitions(update: () => void) {
  const style = document.createElement("style");
  style.appendChild(document.createTextNode("*{transition:none!important}"));
  document.head.appendChild(style);
  update();
  window.getComputedStyle(document.body);
  window.setTimeout(() => style.remove(), 0);
}

function applyTheme(attribute: AppThemeProviderProps["attribute"], resolvedTheme: ResolvedTheme) {
  const root = document.documentElement;
  if (attribute === "class") {
    root.classList.remove("light", "dark");
    root.classList.add(resolvedTheme);
    return;
  }
  root.setAttribute(attribute ?? "data-theme", resolvedTheme);
}

const syncTheme = createQueuedUserSettingsSyncWithResponse<Theme>((theme) => ({ theme }));

/** The browser copy serves pages shown before sign-in and users who have not chosen yet. */
function writeThemeCopy(storageKey: string, theme: Theme) {
  try {
    window.localStorage.setItem(storageKey, theme);
  } catch {
    // The server keeps the choice.
  }
}

/** The saved theme belongs to the user settings. A choice shows at once while its save is pending. */
function useSavedTheme(storageKey: string, defaultTheme: Theme) {
  const store = useOptionalAppStoreApi();
  const serverTheme = useOptionalAppStore((state) => state.userSettings.theme, null);
  const [browserTheme] = useState<Theme>(() => readStoredTheme(storageKey, defaultTheme));
  const [pendingTheme, setPendingTheme] = useState<Theme | null>(null);
  const latestSave = useRef(0);

  useEffect(() => {
    if (serverTheme) writeThemeCopy(storageKey, serverTheme);
  }, [serverTheme, storageKey]);

  const saveTheme = useCallback(
    async (nextTheme: Theme) => {
      if (!store) return;
      const save = ++latestSave.current;
      setPendingTheme(nextTheme);
      try {
        const response = await syncTheme(nextTheme);
        const { userSettings, setUserSettings } = store.getState();
        setUserSettings(mapLatestUserSettingsResponse(response, userSettings));
      } finally {
        if (save === latestSave.current) setPendingTheme(null);
      }
    },
    [store],
  );

  return { savedTheme: pendingTheme ?? serverTheme ?? browserTheme, saveTheme };
}

function useThemePreference(storageKey: string, defaultTheme: Theme, systemTheme: ResolvedTheme) {
  const { savedTheme, saveTheme } = useSavedTheme(storageKey, defaultTheme);
  const [preview, setPreview] = useState<Theme | null>(null);
  const theme = preview ?? savedTheme;
  // A preview that got saved must follow later changes again.
  useEffect(() => {
    setPreview((current) => (current === savedTheme ? null : current));
  }, [savedTheme]);
  const { inventory, definitions, error, refresh, selectInstalled, cancelSelection } =
    useThemeInventory(theme);
  const selectionRevision = useRef(0);
  const latestSavedTheme = useRef(savedTheme);
  latestSavedTheme.current = savedTheme;
  // Appearance saves and definition fetches can both outlive a newer selection.
  const captureThemeSaveGuard = useCallback(() => {
    const revision = selectionRevision.current;
    const saved = latestSavedTheme.current;
    return () => revision === selectionRevision.current && saved === latestSavedTheme.current;
  }, []);
  const persist = useCallback(
    (nextTheme: Theme) => {
      cancelSelection();
      selectionRevision.current++;
      setPreview(null);
      return saveTheme(nextTheme);
    },
    [cancelSelection, saveTheme],
  );

  const selectTheme = useCallback(
    async (nextTheme: Theme) => {
      if (!isThemeSelection(nextTheme)) return;
      if (!nextTheme.startsWith("theme:")) return persist(nextTheme);
      selectionRevision.current++;
      const current = captureThemeSaveGuard();
      let saving: Promise<void> | undefined;
      await selectInstalled(nextTheme, (choice) => {
        if (current()) saving = persist(choice);
      });
      return saving;
    },
    [captureThemeSaveGuard, selectInstalled, persist],
  );

  const assertThemeReady = useCallback(
    (nextTheme: Theme) => {
      if (!nextTheme.startsWith("theme:")) return;
      const candidate = resolveEffectiveTheme(nextTheme, systemTheme, inventory, definitions);
      if (candidate.status !== "ready") throw new Error(t("plugins:failedToLoadPlugins"));
    },
    [systemTheme, inventory, definitions],
  );

  const setTheme = useCallback(
    (nextTheme: string) => {
      if (!isThemeSelection(nextTheme)) return;
      assertThemeReady(nextTheme);
      persist(nextTheme).catch(() => toast.error(t("common:commandThemeFailed")));
    },
    [assertThemeReady, persist],
  );

  const previewTheme = useCallback(
    (nextTheme: string) => {
      if (!isThemeSelection(nextTheme)) return;
      cancelSelection();
      setPreview(nextTheme === latestSavedTheme.current ? null : nextTheme);
    },
    [cancelSelection],
  );

  const restoreTheme = useCallback(() => {
    cancelSelection();
    setPreview(null);
  }, [cancelSelection]);

  return {
    theme,
    savedTheme,
    setTheme,
    selectTheme,
    captureThemeSaveGuard,
    assertThemeReady,
    restoreTheme,
    previewTheme,
    inventory,
    definitions,
    error,
    refresh,
  };
}

export function AppThemeProvider({
  children,
  attribute = "class",
  defaultTheme = "system",
  enableSystem = true,
  disableTransitionOnChange = false,
  storageKey = "theme",
}: AppThemeProviderProps) {
  const [systemTheme, setSystemTheme] = useState<ResolvedTheme>(() => getSystemTheme());
  const {
    theme,
    savedTheme,
    setTheme,
    selectTheme,
    captureThemeSaveGuard,
    assertThemeReady,
    restoreTheme,
    previewTheme,
    inventory,
    definitions,
    error,
    refresh,
  } = useThemePreference(storageKey, defaultTheme, systemTheme);
  const bases = useRef(new Map<string, ResolvedTheme>());
  const effectiveTheme = useMemo(
    () =>
      resolveEffectiveTheme(
        theme,
        enableSystem ? systemTheme : "light",
        inventory,
        definitions,
        bases.current.get(theme),
      ),
    [theme, enableSystem, systemTheme, inventory, definitions],
  );
  const resolvedTheme = effectiveTheme.base;
  useEffect(() => {
    if (effectiveTheme.definition) bases.current.set(theme, effectiveTheme.base);
  }, [theme, effectiveTheme]);

  useEffect(() => {
    const media = window.matchMedia?.("(prefers-color-scheme: dark)");
    if (!media) return;
    const listener = () => setSystemTheme(getSystemTheme());
    media.addEventListener("change", listener);
    return () => media.removeEventListener("change", listener);
  }, []);

  useLayoutEffect(() => {
    const update = () => {
      applyTheme(attribute, resolvedTheme);
      applyThemeColors(document.documentElement, effectiveTheme);
    };
    if (disableTransitionOnChange) {
      withDisabledTransitions(update);
      return;
    }
    update();
  }, [attribute, disableTransitionOnChange, resolvedTheme, effectiveTheme]);

  const value = useMemo<ThemeContextValue>(
    () => ({
      theme,
      savedTheme,
      setTheme,
      selectTheme,
      captureThemeSaveGuard,
      previewTheme,
      assertThemeReady,
      restoreTheme,
      resolvedTheme,
      systemTheme,
      effectiveTheme,
      themeInventory: inventory,
      themeError: error,
      refreshThemes: refresh,
    }),
    [
      setTheme,
      selectTheme,
      captureThemeSaveGuard,
      assertThemeReady,
      previewTheme,
      resolvedTheme,
      restoreTheme,
      savedTheme,
      systemTheme,
      theme,
      effectiveTheme,
      inventory,
      error,
      refresh,
    ],
  );

  return <ThemeContext.Provider value={value}>{children}</ThemeContext.Provider>;
}

export function useTheme(): ThemeContextValue {
  const value = useContext(ThemeContext);
  if (value) return value;
  return {
    theme: "system",
    savedTheme: "system",
    setTheme: () => {},
    selectTheme: async () => {},
    captureThemeSaveGuard: () => () => true,
    previewTheme: () => {},
    assertThemeReady: () => {},
    restoreTheme: () => {},
    resolvedTheme: getSystemTheme(),
    systemTheme: getSystemTheme(),
    effectiveTheme: {
      reference: "system",
      base: getSystemTheme(),
      digest: getSystemTheme(),
      status: "ready",
    },
    themeInventory: null,
    themeError: null,
    refreshThemes: () => {},
  };
}
