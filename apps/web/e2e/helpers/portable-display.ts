import { devices, expect, type Browser, type BrowserContext, type Page } from "@playwright/test";
import type { BackendContext } from "../fixtures/backend";
import type { ApiClient } from "./api-client";

export const APPEARANCE_URL = "/settings/preferences/appearance";
const PHONE = devices["Pixel 5"];

type BrowserOptions = {
  phone?: boolean;
  /** Values an older Kandev version left in this browser. */
  theme?: string;
  locale?: string;
};

/** Another browser of the same user, with only the storage it is given. */
export async function openBrowser(
  browser: Browser,
  backend: BackendContext,
  { phone = false, theme, locale }: BrowserOptions = {},
): Promise<{ context: BrowserContext; page: Page }> {
  const context = await browser.newContext({
    ...(phone ? PHONE : { viewport: { width: 1280, height: 900 } }),
    baseURL: backend.frontendUrl,
    colorScheme: "light",
  });
  if (locale) {
    await context.addCookies([{ name: "kandev_locale", value: locale, url: backend.frontendUrl }]);
  }
  const page = await context.newPage();
  await page.addInitScript(
    ({ port, oldTheme }) => {
      localStorage.setItem("kandev.onboarding.completed", "true");
      window.__KANDEV_API_PORT = port;
      if (oldTheme && !sessionStorage.getItem("seeded")) localStorage.setItem("theme", oldTheme);
      sessionStorage.setItem("seeded", "1");
    },
    { port: String(backend.port), oldTheme: theme },
  );
  return { context, page };
}

export async function savedDisplay(apiClient: ApiClient) {
  const { settings } = await apiClient.getUserSettings();
  return { theme: settings.theme, locale: settings.locale };
}

export async function expectDisplay(page: Page, theme: "light" | "dark", locale: string) {
  await expect(page.locator("html")).toHaveClass(new RegExp(`(^|\\s)${theme}(\\s|$)`));
  await expect(page.locator("html")).toHaveAttribute("lang", locale);
}

/** Load a page whose application never starts, to see what is there before it. */
export async function expectFirstPaint(page: Page, theme: "light" | "dark", locale: string) {
  await page.route("**/assets/*.js", (route) => route.abort());
  await page.goto(APPEARANCE_URL, { waitUntil: "commit" });
  await expectDisplay(page, theme, locale);
  await expect(page.locator("#root")).toBeEmpty();
  await page.unroute("**/assets/*.js");
}
