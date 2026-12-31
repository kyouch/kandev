---
status: active
system: ui
created: 2026-12-31
owners:
  - kandev
---

# Portable Display Preferences Requirements

## Overview

A person who uses Kandev from several browsers chooses a theme and a language once.
Both are personal settings: the server saves them for the user, and every browser
shows them. Until now each browser kept its own.

This document owns where the two choices live, how browsers follow them and how old
browser values move. [Application themes](application-themes.md) owns the themes and
their selection. [Internationalization](../../platform/requirements/i18n.md) owns the
languages and the switcher.

## Terminology

- **Saved value:** the theme or language stored in the user settings.
- **Browser copy:** the last theme and language a browser showed, kept in that browser.
- **Old browser value:** a theme or language that a browser kept before this capability.

## Requirements

### REQ-UI-PORTABLE-DISPLAY-001: The choice belongs to the user

**Intent:** Choose a theme and a language once and see them on every device.

#### Acceptance criteria

- **AC-UI-PORTABLE-DISPLAY-001.1:** Choosing a theme or a language, wherever Kandev
  offers the choice, shall save it for the user on the server. Every browser of that
  user shall show it after loading a page.
- **AC-UI-PORTABLE-DISPLAY-001.2:** A browser that is already open shall follow a new
  saved value without a reload. An unsaved theme preview in that browser shall stay
  until it is saved or discarded.
- **AC-UI-PORTABLE-DISPLAY-001.3:** Computers and phones shall share one saved theme
  and one saved language. Other users shall keep their own.
- **AC-UI-PORTABLE-DISPLAY-001.4:** A choice shall show at once. When saving fails,
  Kandev shall show an error and return to the saved value. The Appearance page keeps
  the unsaved theme as a draft, so that the person can try again.

### REQ-UI-PORTABLE-DISPLAY-002: Old browser values move once

**Intent:** Keep what a person sees today without letting an old browser undo a newer
choice.

#### Acceptance criteria

- **AC-UI-PORTABLE-DISPLAY-002.1:** After the update, the first page a signed-in user
  loads shall take over the valid old browser values for each of the two settings that
  has no saved value.
- **AC-UI-PORTABLE-DISPLAY-002.2:** An old browser value shall never replace a saved
  value, no matter when that browser is opened. The browser shall show the saved value.
- **AC-UI-PORTABLE-DISPLAY-002.3:** A browser shall offer its old values only once. The
  browser copy that it keeps later shall never become another user's saved value.

### REQ-UI-PORTABLE-DISPLAY-003: The page starts in the right theme and language

**Intent:** Never show another theme or language first.

#### Acceptance criteria

- **AC-UI-PORTABLE-DISPLAY-003.1:** The first paint for a signed-in user shall use the
  light or dark scheme of the saved theme and the saved language, also in a browser that
  was never used before.
- **AC-UI-PORTABLE-DISPLAY-003.2:** Pages before sign-in, and users without a saved value,
  shall use the browser copy. Without a copy, the theme shall follow the operating system
  and the language shall follow the browser.

## Out of scope

- **A different theme or language for one device.** **System** already follows the light
  or dark mode of each device.
- **The other settings a browser still keeps:** animations, sounds, panel sizes and the
  Enabled switches of integrations.
- **The colors of an installed theme on the first paint.** They load after sign-in is
  confirmed, as [application themes](application-themes.md) describes.
