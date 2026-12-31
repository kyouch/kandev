import type { BootPayload } from "@/src/boot-payload";

/**
 * Select the scheme before the first paint. Runs at the start of the body, after
 * the server's boot payload, and is inlined as source: it can't use imports.
 * The browser copy applies before sign-in and while the user has no saved theme.
 */
export function bootstrapTheme() {
  const boot = (window as Window & { __KANDEV_BOOT_PAYLOAD__?: BootPayload })
    .__KANDEV_BOOT_PAYLOAD__?.initialState;
  let preference: string | null | undefined = boot?.userSettings?.theme;
  try {
    preference ??= localStorage.getItem("theme");
  } catch {
    /* Storage can be unavailable in restricted browsers. */
  }
  const installed = boot?.themeInventory?.themes.find(
    (theme) => "theme:" + theme.package_id + "/" + theme.key === preference,
  );
  const system = matchMedia("(prefers-color-scheme: dark)").matches ? "dark" : "light";
  const base =
    preference === "dark" || preference === "light" ? preference : (installed?.base ?? system);
  document.documentElement.classList.add(base);
  document.documentElement.style.colorScheme = base;
}
