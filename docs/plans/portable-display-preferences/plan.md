---
created: 2026-12-31
status: implemented
requirements:
  - REQ-UI-PORTABLE-DISPLAY-001
  - REQ-UI-PORTABLE-DISPLAY-002
  - REQ-UI-PORTABLE-DISPLAY-003
system_design:
  - ../../specs/ui/system-design/portable-display-preferences.md
legacy_specs: []
---

# Implementation Plan: Theme and language on every device

## Overview

First step of [#6514](https://github.com/kdlbs/kandev/issues/6514). The theme and the
language are saved in each browser, so a person with several devices sets them again on
each one. Save them [for the user](../../specs/ui/requirements/portable-display-preferences.md)
in the existing user settings, move old browser values once, and keep the first paint
free of another theme or language.

## Scope

### In scope

- `theme` and `locale` in the user settings, with the live event and the boot payload.
- `browser_import`, which stores old browser values only where the user has none. Later
  steps of #6514 can add their settings to it.
- The first paint from the boot payload, the browser copy for pages before sign-in.
- The texts in every supported locale, the public docs, and decision 0041.

### Out of scope

- The other settings that a browser keeps. They follow in steps of their own.
- A different theme or language for one device.
- Schema changes. The settings are one JSON document.

## Technical approach

**Server.** Both values are empty until the user chooses. The import is applied inside the
revision-checked update, so two browsers can't overwrite each other. The saved language
goes into `runtime.locale` of the boot payload and replaces the cookie there.

**Theme.** `AppThemeProvider` reads the saved theme from the settings store. A choice shows
at once while it is saved, and a failed save falls back to the saved value. The Appearance
page sends the theme together with its other settings.

**Language.** One hook activates the saved language and saves a new choice.

**First paint.** The inline theme script moves from the start of the head to the start of
the body, after the boot payload. It reads the saved theme there.

**Browser tests.** Many tests set a theme or language in one browser. The fixtures mark
their browsers as already imported and reset both values, so that nothing carries over.

## ASCII UI preview

UI-01. The language section in Settings > Preferences > Appearance, desktop and phone.
Only the help text changes. Covers AC-UI-PORTABLE-DISPLAY-001.1.

```text
  Display language
  [ English               v ]
  Changes the language of the Kandev interface. Applies immediately
  on all your devices. Task titles, chat, and other content you
  create are not translated.
```

UI-02. A failed save, desktop and phone. Covers AC-UI-PORTABLE-DISPLAY-001.4.

```text
  (!) Could not save the language. Try again.

  Display language
  [ English               v ]     back to the saved language
```

Required: no other theme or language is visible at the start of a page.

## Tests

| Criterion | Evidence |
| --- | --- |
| 001.1, 001.2, 001.4 | `display_preferences_test.go`, `app-theme.test.tsx`, `use-saved-locale.test.tsx`, `appearance-theme-save.test.tsx` |
| 002.1, 002.2, 002.3 | `display_preferences_test.go`, `use-browser-preference-import.test.tsx` |
| 003.1, 003.2 | `boot_display_preferences_test.go`, `theme-bootstrap.test.ts` |

## E2E tests

| Criterion | Test |
| --- | --- |
| 001.1, 001.2, 001.4, 002.1, 002.2, 003.1 | `portable-display.spec.ts` (`chromium`) |
| 001.1, 001.2, 001.3 | `mobile-portable-display.spec.ts` (`mobile-chrome`) |

The existing theme and language tests stay as controls.

## Work orders

- [x] [Task 01: Save the theme and language for the user](task-01-theme-and-language.md)

## Verification results

- 8,406 web tests of the changed parts passed, with typecheck, lint and locale checks.
- The Go tests of the user, settings catalog, web app, i18n and boot packages passed, with
  Go lint. The full suites and the PostgreSQL variants did not run on this machine.
- Three new browser tests on desktop and one on the emulated phone passed. The existing
  theme and language tests passed as controls: 21 on desktop and 8 on the emulated phone.
- 102 more existing browser tests that set a theme or language themselves passed before the
  last rebase, 59 on desktop and 43 on the emulated phone.

## Risks

- Two browsers can hold different old values. The first one that opens after the update
  decides, as with the task colors.
- A person who wants different fixed themes on two devices can't have them any more.
