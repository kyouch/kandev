import { expect, test } from "../../fixtures/test-base";
import {
  APPEARANCE_URL,
  expectDisplay,
  openBrowser,
  savedDisplay,
} from "../../helpers/portable-display";

// @covers AC-UI-PORTABLE-DISPLAY-001.1 AC-UI-PORTABLE-DISPLAY-001.2 AC-UI-PORTABLE-DISPLAY-001.3
test("a phone and a computer show the same theme and language", async ({
  testPage,
  browser,
  backend,
  apiClient,
  prCapture,
}) => {
  const computer = await openBrowser(browser, backend);
  try {
    await testPage.goto("/");
    await computer.page.goto(APPEARANCE_URL);
    await expect(computer.page.getByLabel("Display language")).toBeVisible();

    await testPage.getByTestId("app-nav-trigger").tap();
    await testPage.getByTestId("mobile-theme-toggle-button").tap();
    await expectDisplay(testPage, "dark", "en");
    await expectDisplay(computer.page, "dark", "en");

    await testPage.goto(APPEARANCE_URL);
    await testPage.getByLabel("Display language").tap();
    await testPage.getByRole("listbox").getByRole("option", { name: "Français" }).tap();
    await expectDisplay(computer.page, "dark", "fr");
    expect(await savedDisplay(apiClient)).toEqual({ theme: "dark", locale: "fr" });

    await computer.page.getByLabel("Langue d'affichage").click();
    await computer.page.getByRole("listbox").getByRole("option", { name: "English" }).click();
    await expect(testPage.getByLabel("Display language")).toContainText("English");
    await prCapture.screenshot("portable-display-phone", {
      caption: "A phone after the language was changed back on a computer",
    });
  } finally {
    await computer.context.close();
  }
});
