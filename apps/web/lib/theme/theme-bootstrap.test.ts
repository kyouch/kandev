import { afterEach, expect, it, vi } from "vitest";
import { bootstrapTheme } from "./theme-bootstrap";
afterEach(() => {
  vi.unstubAllGlobals();
  localStorage.clear();
  document.documentElement.className = "";
  delete (window as { __KANDEV_BOOT_PAYLOAD__?: unknown }).__KANDEV_BOOT_PAYLOAD__;
});

function bootWith(theme: string | null, copy: string | null, systemDark: boolean) {
  vi.stubGlobal("matchMedia", () => ({ matches: systemDark }));
  if (copy) localStorage.setItem("theme", copy);
  Object.assign(window, {
    __KANDEV_BOOT_PAYLOAD__: {
      initialState: {
        userSettings: { theme },
        themeInventory: { themes: [{ package_id: "aurora", key: "night", base: "dark" }] },
      },
    },
  });
  // The page inlines the source, so it must work without its module.
  new Function(`(${bootstrapTheme.toString()})()`)();
  return document.documentElement.className;
}

// @covers AC-UI-PORTABLE-DISPLAY-003.1
it.each([
  ["the saved theme over an old browser copy", "dark", "light", false, "dark"],
  ["the base of an installed theme", "theme:aurora/night", null, false, "dark"],
  ["the system scheme for a missing theme", "theme:aurora/gone", null, true, "dark"],
  ["the browser copy without a saved theme", null, "dark", false, "dark"],
  ["the system scheme when it is the saved choice", "system", "dark", false, "light"],
])("paints %s first", (_, saved, copy, systemDark, expected) => {
  expect(bootWith(saved, copy, systemDark)).toBe(expected);
});
it("never treats a stored package reference as trusted palette data", () => {
  localStorage.setItem("theme", "theme:example/night");
  vi.stubGlobal("matchMedia", () => ({ matches: true }));
  bootstrapTheme();
  expect(document.documentElement.className).toBe("dark");
});
it("boots when browser storage throws", () => {
  vi.stubGlobal("localStorage", {
    getItem() {
      throw new Error("denied");
    },
  });
  vi.stubGlobal("matchMedia", () => ({ matches: false }));
  bootstrapTheme();
  expect(document.documentElement.className).toBe("light");
});
