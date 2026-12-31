---
status: current
system: ui
requirements:
  - REQ-UI-PORTABLE-DISPLAY-001
  - REQ-UI-PORTABLE-DISPLAY-002
  - REQ-UI-PORTABLE-DISPLAY-003
---

# Portable Display Preferences

## Context

[Decision 0041](../../../decisions/0041-backend-owned-portable-user-settings.md) makes the
backend the owner of portable preferences. The theme and the language join the existing
user settings. They add no table, endpoint or event.

## Data and contracts

| Field | Values | Empty |
| --- | --- | --- |
| `theme` | `system`, `light`, `dark` or `theme:<package>/<variant>` | No choice yet |
| `locale` | A supported locale. Other spellings are normalized. | No choice yet |
| `browser_import` | Write-only object with an optional `theme` and `locale` | |

`GET` and `PATCH /api/v1/user/settings`, the `user.settings.updated` event and the boot
payload carry both fields. An empty string in a `PATCH` clears the choice. The boot
payload sends `null` for a missing choice, so that a browser can tell it from a saved
**System**.

`applyDisplayPreferences` in `internal/user/service` validates the values. It checks the
shape of an installed theme reference, not that the theme exists. A theme can be removed
and come back, and the reference has to survive that.

`browser_import` is applied inside the revision-checked update. Each value is stored only
while the saved one is empty. When two browsers import at the same time, one of them is
retried against the result of the other and stores nothing.

## Following the saved value

| Part | Responsibility |
| --- | --- |
| `useSavedTheme` in `components/theme/app-theme.tsx` | Reads the theme from the settings store, shows a pending choice at once and saves through the shared settings queue. |
| `hooks/domains/settings/use-saved-locale.ts` | Activates the saved language and saves a new choice the same way. |
| `hooks/domains/settings/use-browser-preference-import.ts` | Offers old browser values once. |

The Appearance page sends its theme in the same request as its other settings, so they are
saved or refused together. The palette and the quick switches save the theme alone.

The displayed theme is the preview, else the pending choice, else the saved value, else the
browser copy. A settings event only changes the saved value, so a preview stays. A failed
save drops the pending choice. That alone returns to the saved value. Several quick choices
are sent in order, and only the last one ends the pending state.

The language works the same way, except that a change loads a catalog first. While a choice
is pending, settings events don't switch the language. When it ends, the saved language is
activated again.

`captureThemeSaveGuard` compares the saved theme, not browser storage, so a choice made in
another browser also stops an older save.

## Browser copy and import

The browser keeps `localStorage["theme"]` and the `kandev_locale` cookie. They are copies:
the saved value overwrites them, and they apply only before sign-in or without a saved value.

An old value looks the same as a copy. `kandev.settings.browserPreferencesImported.v1` marks
that this browser was asked. The mark is set after the server answered, or when there was
nothing to offer. A failed import is tried again on the next page load. Once the mark is set,
the copies are never sent again, because the next person who signs in here can be someone else.

## First paint

`bootPayload` puts the saved language into `runtime.locale`, which sets `<html lang>` and
selects the one catalog that is loaded before React mounts. Without a saved language the
cookie and `Accept-Language` decide, as before. Signed-out pages have no user settings and
take the same path.

`bootstrapTheme` is an inline script. It runs as the first element of the body, because the
server puts the boot payload at the end of the head. Browsers don't paint before the body
starts, so there is no other scheme to see. The script reads the saved theme, then the
browser copy. For an installed theme it takes the light or dark base from the inventory in
the payload.

## Failure and recovery

- **Storage is blocked:** the saved values still apply. The import does not run.
- **A saved theme is not installed:** its reference stays, with the base or system scheme,
  as in [application themes](application-themes.md).
- **A saved language is no longer supported:** it is ignored, and the browser decides.
- **The browser demo** has no server. It accepts both choices, and the browser copy keeps them.
- **An older Kandev version runs again:** it ignores the two fields and drops them with its
  next settings write. After the next update, that browser is not asked again.

## Requirement mapping

| Requirement | Section |
| --- | --- |
| REQ-UI-PORTABLE-DISPLAY-001 | Data and contracts, Following the saved value |
| REQ-UI-PORTABLE-DISPLAY-002 | Data and contracts, Browser copy and import |
| REQ-UI-PORTABLE-DISPLAY-003 | First paint |
