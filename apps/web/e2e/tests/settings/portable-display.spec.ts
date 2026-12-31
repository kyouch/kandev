import { expect, test } from "../../fixtures/test-base";
import {
  APPEARANCE_URL,
  expectDisplay,
  expectFirstPaint,
  openBrowser,
  savedDisplay,
} from "../../helpers/portable-display";

test.describe("theme and language on every device", () => {
  // @covers AC-UI-PORTABLE-DISPLAY-001.1 AC-UI-PORTABLE-DISPLAY-001.2 AC-UI-PORTABLE-DISPLAY-003.1
  test("follows a choice live, after a reload and in a new browser", async ({
    testPage,
    browser,
    backend,
    apiClient,
    prCapture,
  }) => {
    const second = await openBrowser(browser, backend);
    const phone = await openBrowser(browser, backend, { phone: true });
    try {
      await testPage.goto(APPEARANCE_URL);
      await second.page.goto(APPEARANCE_URL);
      await expectDisplay(second.page, "light", "en");
      await expect(second.page.getByLabel("Display language")).toBeVisible();

      await testPage.locator("#theme").click();
      await testPage.getByRole("option", { name: "Dark", exact: true }).click();
      await expectDisplay(testPage, "dark", "en");
      // A preview stays in the browser that shows it.
      expect(await savedDisplay(apiClient)).toEqual({ theme: "", locale: "" });
      await testPage.getByRole("button", { name: "Save changes", exact: true }).click();
      await expectDisplay(second.page, "dark", "en");
      await expect(second.page.locator("#theme")).toContainText("Dark");

      await testPage.getByLabel("Display language").click();
      await testPage.getByRole("listbox").getByRole("option", { name: "Français" }).click();
      await expectDisplay(second.page, "dark", "fr");
      await expect(second.page.getByLabel("Langue d'affichage")).toContainText("Français");
      expect(await savedDisplay(apiClient)).toEqual({ theme: "dark", locale: "fr" });
      await prCapture.screenshot("portable-display-second-browser", {
        page: second.page,
        caption: "A second browser follows the theme and language saved in the first one",
      });

      await second.page.reload();
      await expectDisplay(second.page, "dark", "fr");

      await expectFirstPaint(phone.page, "dark", "fr");
      await phone.page.goto(APPEARANCE_URL);
      await expect(phone.page.getByLabel("Langue d'affichage")).toContainText("Français");
      await expectDisplay(phone.page, "dark", "fr");
    } finally {
      await second.context.close();
      await phone.context.close();
    }
  });

  // @covers AC-UI-PORTABLE-DISPLAY-002.1 AC-UI-PORTABLE-DISPLAY-002.2
  test("takes old browser values over once and never over a newer choice", async ({
    testPage: _testPage,
    browser,
    backend,
    apiClient,
  }) => {
    const first = await openBrowser(browser, backend, { theme: "dark", locale: "fr" });
    const old = await openBrowser(browser, backend, { theme: "light", locale: "ja" });
    try {
      await first.page.goto(APPEARANCE_URL);
      await expect.poll(() => savedDisplay(apiClient)).toEqual({ theme: "dark", locale: "fr" });
      await expectDisplay(first.page, "dark", "fr");

      await old.page.goto(APPEARANCE_URL);
      await expect(old.page.getByLabel("Langue d'affichage")).toBeVisible();
      await expectDisplay(old.page, "dark", "fr");
      await expect.poll(() => old.page.evaluate(() => localStorage.getItem("theme"))).toBe("dark");
      expect(await savedDisplay(apiClient)).toEqual({ theme: "dark", locale: "fr" });
    } finally {
      await first.context.close();
      await old.context.close();
    }
  });

  // @covers AC-UI-PORTABLE-DISPLAY-001.4
  test("returns to the saved values when saving fails", async ({ testPage, apiClient }) => {
    await testPage.goto(APPEARANCE_URL);
    await expect(testPage.getByLabel("Display language")).toBeVisible();
    await testPage.route("**/api/v1/user/settings", (route) =>
      route.request().method() === "PATCH"
        ? route.fulfill({ status: 500, json: { error: "unavailable" } })
        : route.fallback(),
    );

    await testPage.getByLabel("Display language").click();
    await testPage.getByRole("listbox").getByRole("option", { name: "Français" }).click();
    await expect(testPage.getByText("Could not save the language. Try again.")).toBeVisible();
    await expectDisplay(testPage, "light", "en");

    await testPage.locator("#theme").click();
    await testPage.getByRole("option", { name: "Dark", exact: true }).click();
    await testPage.getByRole("button", { name: "Save changes", exact: true }).click();
    await expect(testPage.getByRole("button", { name: "Retry save" })).toBeVisible();
    await expect(testPage.locator("#theme")).toHaveAttribute("data-settings-dirty", "true");
    await testPage.getByRole("button", { name: "Reset", exact: true }).click();
    await expectDisplay(testPage, "light", "en");
    expect(await savedDisplay(apiClient)).toEqual({ theme: "", locale: "" });
  });
});
