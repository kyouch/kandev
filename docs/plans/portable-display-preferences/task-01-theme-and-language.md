---
id: "01-theme-and-language"
specification_version: 1
title: "Save the theme and language for the user"
status: done
wave: 1
depends_on: []
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-UI-PORTABLE-DISPLAY-001
  - REQ-UI-PORTABLE-DISPLAY-002
  - REQ-UI-PORTABLE-DISPLAY-003
acceptance_criteria:
  - AC-UI-PORTABLE-DISPLAY-001.1
  - AC-UI-PORTABLE-DISPLAY-001.2
  - AC-UI-PORTABLE-DISPLAY-001.3
  - AC-UI-PORTABLE-DISPLAY-001.4
  - AC-UI-PORTABLE-DISPLAY-002.1
  - AC-UI-PORTABLE-DISPLAY-002.2
  - AC-UI-PORTABLE-DISPLAY-002.3
  - AC-UI-PORTABLE-DISPLAY-003.1
  - AC-UI-PORTABLE-DISPLAY-003.2
system_design:
  - ../../specs/ui/system-design/portable-display-preferences.md
---

# Task 01: Save the theme and language for the user

## Summary

Move the theme and the language from the browser to the user settings. Every browser of
the user shows them, open ones follow at once, and old browser values move once.

## In scope

- Both settings from storage to the web store, including the event and the boot payload.
- The one-time import, the first paint and the return to the saved value after a failure.
- Texts in every supported locale, `docs/public/appearance.md` and `docs/public/feature-status.md`.

## Out of scope

- Animations, sounds, panel sizes and integration switches.
- Schema changes.

## Acceptance

- A choice on one device shows on the others, live and after a reload.
- An old browser value fills an empty setting once and never replaces a saved one.
- A page starts in the saved theme and language, also in a new browser.

## ASCII UI preview

See the [full preview](plan.md#ascii-ui-preview). UI-01 covers
AC-UI-PORTABLE-DISPLAY-001.1, UI-02 covers AC-UI-PORTABLE-DISPLAY-001.4.

```text
UI-01, desktop and phone
  Display language
  [ English               v ]
  Changes the language of the Kandev interface. Applies immediately
  on all your devices. Task titles, chat, and other content you
  create are not translated.

UI-02
  (!) Could not save the language. Try again.
```

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/backendapp/boot_display_preferences_test.go",
    "apps/backend/internal/backendapp/boot_state_mappers.go",
    "apps/backend/internal/backendapp/boot_state_task_detail.go",
    "apps/backend/internal/backendapp/helpers.go",
    "apps/backend/internal/settingscatalog/defaults.go",
    "apps/backend/internal/user/controller/controller.go",
    "apps/backend/internal/user/dto/dto.go",
    "apps/backend/internal/user/models/display_preferences.go",
    "apps/backend/internal/user/models/models.go",
    "apps/backend/internal/user/service/display_preferences.go",
    "apps/backend/internal/user/service/display_preferences_test.go",
    "apps/backend/internal/user/service/service.go",
    "apps/backend/internal/user/store/display_preferences_test.go",
    "apps/backend/internal/user/store/sqlite.go",
    "apps/web/components/settings/appearance-settings-state.ts",
    "apps/web/components/settings/appearance-theme-save.test.tsx",
    "apps/web/components/settings/general-settings.test.tsx",
    "apps/web/components/settings/general-settings.tsx",
    "apps/web/components/settings/language-settings.tsx",
    "apps/web/components/theme-provider.test.tsx",
    "apps/web/components/theme/app-theme.test.tsx",
    "apps/web/components/theme/app-theme.tsx",
    "apps/web/e2e/fixtures/docker-test-base.ts",
    "apps/web/e2e/fixtures/kubernetes-test-base.ts",
    "apps/web/e2e/fixtures/ssh-test-base.ts",
    "apps/web/e2e/fixtures/test-base.ts",
    "apps/web/e2e/helpers/api-client.ts",
    "apps/web/e2e/helpers/portable-display.ts",
    "apps/web/e2e/tests/i18n/language-switch.spec.ts",
    "apps/web/e2e/tests/i18n/lazy-catalogs.spec.ts",
    "apps/web/e2e/tests/settings/mobile-portable-display.spec.ts",
    "apps/web/e2e/tests/settings/portable-display.spec.ts",
    "apps/web/hooks/domains/settings/use-browser-preference-import.test.tsx",
    "apps/web/hooks/domains/settings/use-browser-preference-import.ts",
    "apps/web/hooks/domains/settings/use-saved-locale.test.tsx",
    "apps/web/hooks/domains/settings/use-saved-locale.ts",
    "apps/web/hooks/use-ensure-user-settings.test.ts",
    "apps/web/lib/browser-demo/http-routes.ts",
    "apps/web/lib/browser-demo/worker.test.ts",
    "apps/web/lib/settings-discovery/contract.generated.json",
    "apps/web/lib/settings-discovery/profile-contract.generated.json",
    "apps/web/lib/ssr/user-settings.ts",
    "apps/web/lib/state/slices/settings/types.ts",
    "apps/web/lib/theme/theme-bootstrap.test.ts",
    "apps/web/lib/theme/theme-bootstrap.ts",
    "apps/web/lib/types/http-user-settings.ts",
    "apps/web/src/app-shell.test.tsx",
    "apps/web/src/app-shell.tsx",
    "apps/web/src/locales/en/settings.json",
    "apps/web/src/locales/fr/settings.json",
    "apps/web/src/locales/ja/settings.json",
    "apps/web/src/locales/ko/settings.json",
    "apps/web/src/locales/pseudo/settings.json",
    "apps/web/src/locales/pt-pt/settings.json",
    "apps/web/src/locales/zh-cn/settings.json",
    "apps/web/src/locales/zh-hk/settings.json",
    "apps/web/src/locales/zh-tw/settings.json",
    "apps/web/vite.config.ts",
    "docs/i18n.md",
    "docs/public/appearance.md",
    "docs/public/feature-status.md"
  ],
  "scenarios": [
    {
      "id": "saved-for-the-user",
      "ac": [
        "AC-UI-PORTABLE-DISPLAY-001.1",
        "AC-UI-PORTABLE-DISPLAY-001.2",
        "AC-UI-PORTABLE-DISPLAY-001.4",
        "AC-UI-PORTABLE-DISPLAY-002.1",
        "AC-UI-PORTABLE-DISPLAY-002.2",
        "AC-UI-PORTABLE-DISPLAY-002.3",
        "AC-UI-PORTABLE-DISPLAY-003.1",
        "AC-UI-PORTABLE-DISPLAY-003.2"
      ],
      "owner": "01-theme-and-language",
      "setup": "User settings without, with one and with both values. Browsers with, without and with invalid old values.",
      "action": "Save, clear and import values, receive changes from another browser, let saves fail or overlap, and build the boot payload.",
      "expected": "Valid values are saved and published. An import fills only empty values, once per browser. The newest choice wins, a failed one returns to the saved value, and the boot payload carries the saved theme and language.",
      "check": "Run the Go tests of the user, settings catalog, web app and boot packages, and the web tests of the theme, the language, the settings and the browser demo.",
      "surfaces": []
    },
    {
      "id": "several-devices",
      "ac": [
        "AC-UI-PORTABLE-DISPLAY-001.1",
        "AC-UI-PORTABLE-DISPLAY-001.2",
        "AC-UI-PORTABLE-DISPLAY-001.3",
        "AC-UI-PORTABLE-DISPLAY-001.4",
        "AC-UI-PORTABLE-DISPLAY-002.1",
        "AC-UI-PORTABLE-DISPLAY-002.2",
        "AC-UI-PORTABLE-DISPLAY-003.1"
      ],
      "owner": "01-theme-and-language",
      "setup": "One server, two desktop browsers and an emulated phone. Two browsers carry different old values.",
      "action": "Change the theme and the language on one device, open the others before and after it, block the application at the start of a page, and refuse a save.",
      "expected": "UI-01 and UI-02 are shown. Open devices follow at once. A new browser starts in the saved theme and language. The second old browser shows the saved values and changes nothing.",
      "check": "Run portable-display.spec.ts and mobile-portable-display.spec.ts, with the existing theme and language tests as controls. Inspect the captures against UI-01, UI-02 and the shared UI review.",
      "surfaces": [
        "desktop/second-browser",
        "phone/language",
        "phone/failed-save"
      ]
    }
  ]
}
```

## Verification

Run from the repository root.

```bash
(cd apps/web && TZ=UTC pnpm exec vitest run --maxWorkers=3 components/theme components/theme-provider.test.tsx components/theme-toggle.test.tsx lib/theme src hooks/domains/settings hooks/domains/plugins hooks/use-ensure-user-settings.test.ts lib/i18n lib/ssr lib/browser-demo lib/ws/handlers lib/settings lib/settings-discovery components/settings components/global-commands.test.tsx components/navigation components/kanban/mobile-menu-utility-actions.test.tsx components/app-sidebar app)
(cd apps/web && pnpm run typecheck && pnpm run lint && pnpm run i18n:check)
(cd apps/backend && go test -trimpath ./internal/user/... ./internal/settingscatalog/... ./internal/webapp/... ./internal/i18n/... && go test -trimpath -run 'UserLocale|MapUserSettings|TaskDetail|WebRuntime|Boot' ./internal/backendapp && go run ./cmd/settings-catalog --check)
(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project chromium e2e/tests/settings/portable-display.spec.ts -- --retries=0)
(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project mobile-chrome e2e/tests/settings/mobile-portable-display.spec.ts -- --retries=0)
(cd apps/web && pnpm e2e:run --host --reuse-build --shards 2 --project chromium e2e/tests/settings/application-themes.spec.ts e2e/tests/i18n/language-switch.spec.ts e2e/tests/i18n/lazy-catalogs.spec.ts e2e/tests/plugins/theme-marketplace.spec.ts e2e/tests/terminal/terminal-theme.spec.ts e2e/tests/settings/toast-theme.spec.ts -- --retries=0)
(cd apps/web && pnpm e2e:run --host --reuse-build --shards 2 --project mobile-chrome e2e/tests/settings/mobile-application-themes.spec.ts e2e/tests/i18n/mobile-language-switch.spec.ts e2e/tests/kanban/mobile-menu-theme-toggle.spec.ts e2e/tests/plugins/mobile-theme-marketplace.spec.ts -- --retries=0)
git diff --check
```

## Files likely touched

- The files in the scenario inputs.

## Dependencies

None.

## Risks

- The theme script now runs after the boot payload. If a page has no payload, it uses the
  browser copy, as before.
- A plugin or a test that writes `localStorage["theme"]` no longer changes the theme of a
  user with a saved one.

## Parallelism

`sequential`

## Inputs

- [Requirement](../../specs/ui/requirements/portable-display-preferences.md) and
  [design](../../specs/ui/system-design/portable-display-preferences.md).
- `apps/web/hooks/use-task-color-migration.ts`: the pattern for the import.

## Results

```json
[
  {
    "id": "saved-for-the-user",
    "attempt": 1,
    "revision": "7bf0bb7c5 + working tree",
    "digest": "d97539a99878c2aec3d26e777e7d5331fdb9f738da23807e8a9973d33443a498",
    "command": "(cd apps/web && TZ=UTC pnpm exec vitest run --maxWorkers=3 components/theme components/theme-provider.test.tsx components/theme-toggle.test.tsx lib/theme src hooks/domains/settings hooks/domains/plugins hooks/use-ensure-user-settings.test.ts lib/i18n lib/ssr lib/browser-demo lib/ws/handlers lib/settings lib/settings-discovery components/settings components/global-commands.test.tsx components/navigation components/kanban/mobile-menu-utility-actions.test.tsx components/app-sidebar app)\n(cd apps/web && pnpm run typecheck && pnpm run lint && pnpm run i18n:check)\n(cd apps/backend && go test -trimpath ./internal/user/... ./internal/settingscatalog/... ./internal/webapp/... ./internal/i18n/... && go test -trimpath -run 'UserLocale|MapUserSettings|TaskDetail|WebRuntime|Boot' ./internal/backendapp && go run ./cmd/settings-catalog --check)",
    "observed": "Both values survive storage, are published and reach the boot payload. Invalid values are refused. An import filled only empty values, and each browser asked once. The newest of several choices won and a failed one returned to the saved value. 8,406 web tests passed. Typecheck, lint, locale checks, Go tests, Go lint and the settings catalog check passed. The full suites and the PostgreSQL variants did not run here.",
    "evidence": [
      "~/.cache/kdev-control/runs/portable-appearance/a1/web.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/typecheck.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/lint.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/i18n.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/go.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/golint.log"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/portable-appearance/a1/web.log": "89893900540ff30807ccff5241d6fc65e81215e32e5a11b5cda69cef778feedf",
      "~/.cache/kdev-control/runs/portable-appearance/a1/typecheck.log": "6a312b01490a77a45ded72497ff17645a7d70c0c799ce15de2ce63245cdf3ea2",
      "~/.cache/kdev-control/runs/portable-appearance/a1/lint.log": "c5a21d193df98eee9696cd73cd82d85dca63044e67b7a0f81f0832732313bcfd",
      "~/.cache/kdev-control/runs/portable-appearance/a1/i18n.log": "bc2737dc29ac1b9b0909c66f8826e55599208ad2255eef445f5b7a3f2f1d055c",
      "~/.cache/kdev-control/runs/portable-appearance/a1/go.log": "2d3c7d55be6896d5753a085b9e9869533796ba50b982550bc7a70632ef85bc45",
      "~/.cache/kdev-control/runs/portable-appearance/a1/golint.log": "e92606b0bf483111dff0a120c315ea165821348f31365020e2468a0059095c47"
    },
    "verdict": "pass",
    "review": {}
  },
  {
    "id": "several-devices",
    "attempt": 1,
    "revision": "7bf0bb7c5 + working tree",
    "digest": "d97539a99878c2aec3d26e777e7d5331fdb9f738da23807e8a9973d33443a498",
    "command": "(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project chromium e2e/tests/settings/portable-display.spec.ts -- --retries=0)\n(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project mobile-chrome e2e/tests/settings/mobile-portable-display.spec.ts -- --retries=0)\n(cd apps/web && pnpm e2e:run --host --reuse-build --shards 2 --project chromium e2e/tests/settings/application-themes.spec.ts e2e/tests/i18n/language-switch.spec.ts e2e/tests/i18n/lazy-catalogs.spec.ts e2e/tests/plugins/theme-marketplace.spec.ts e2e/tests/terminal/terminal-theme.spec.ts e2e/tests/settings/toast-theme.spec.ts -- --retries=0)\n(cd apps/web && pnpm e2e:run --host --reuse-build --shards 2 --project mobile-chrome e2e/tests/settings/mobile-application-themes.spec.ts e2e/tests/i18n/mobile-language-switch.spec.ts e2e/tests/kanban/mobile-menu-theme-toggle.spec.ts e2e/tests/plugins/mobile-theme-marketplace.spec.ts -- --retries=0)",
    "observed": "A change on one device showed on the others at once, after a reload and in a new browser. With the application blocked, the page already had the saved theme and language. The first old browser filled the empty settings, the second one changed nothing. A refused save returned to the saved values with a message. 4 new browser tests passed. The controls passed, 21 tests on desktop and 8 on the emulated phone. 102 more tests that set a theme or language themselves, and the hand test, ran before the last rebase, which changed one shared file of test helper types. A hand test with four browsers gave the same picture, and a recording of every frame at the start of five pages showed one theme and one language each.",
    "evidence": [
      "~/.cache/kdev-control/runs/portable-appearance/a1/e2e-desktop.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/e2e-phone.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/control-desktop.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/control-phone.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-desktop1.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-desktop2.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-phone1.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-phone2.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/hand.log",
      "~/.cache/kdev-control/runs/portable-appearance/a1/flash.log"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/portable-appearance/a1/e2e-desktop.log": "12dd3dcd2708b211ade21337106167e2a598b6fd2d1033c8d3221c1febc8e387",
      "~/.cache/kdev-control/runs/portable-appearance/a1/e2e-phone.log": "63472fe2561eb5838b4327b778c43883ac56bba722c22ac806f188e9f9855848",
      "~/.cache/kdev-control/runs/portable-appearance/a1/control-desktop.log": "17edf97cb16df7dbe200911c47dfd5a5883ad25af35e063c6a1b2322d9c23040",
      "~/.cache/kdev-control/runs/portable-appearance/a1/control-phone.log": "840401f1b686e0510cac78df379e9e864fd1461991f1cd4ed41123f8b0a5133e",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-desktop1.log": "a474967abfa55c095ccaed3afd91878f51c1899a9edef26aa47cf8347b370bf8",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-desktop2.log": "8871ba25c1087df84710d85ee4f3e4cb5cc1d719dee7471345dbfc606e752ada",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-phone1.log": "b2a92005cc0c5c05b899481a047f94a7bad378db75e423e769fb48d0374b5f45",
      "~/.cache/kdev-control/runs/portable-appearance/a1/extra-phone2.log": "b13856b6fa6508bf6fe21a5775d65f30f67bfeb4576de4f378b1f3dbacc652c8",
      "~/.cache/kdev-control/runs/portable-appearance/a1/hand.log": "7a608db3b7a9da108461621876275e7387ed335607cbc0c75b749e7faa5f6075",
      "~/.cache/kdev-control/runs/portable-appearance/a1/flash.log": "0cf149b024fdd75c10b20ff7daf68d502ff36c74c02845cc94e5012a833f9c6a",
      "~/.cache/kdev-control/runs/portable-appearance/a1/desktop-second-browser.png": "5f49cf108c700799b70093a055cd1f8ca9ee9c59822875b6256fed5149232a0b",
      "~/.cache/kdev-control/runs/portable-appearance/a1/phone-language.png": "2897c9068222d174fdd705c7a094467f28134299d6097228314cf90d1b2cdf73",
      "~/.cache/kdev-control/runs/portable-appearance/a1/phone-failed-save.png": "66d8ccf38bc4f9828d5bb4cb4649502b0f7c601555b2dbc559617e87ad43d1d1"
    },
    "verdict": "pass",
    "review": {
      "desktop/second-browser": {
        "capture": "~/.cache/kdev-control/runs/portable-appearance/a1/desktop-second-browser.png",
        "simplicity_verdict": "pass",
        "simplicity": "The page has no new control. The theme and the language changed by themselves.",
        "visual_verdict": "pass",
        "visual": "Dark theme and French texts everywhere, nothing cut off or mixed."
      },
      "phone/language": {
        "capture": "~/.cache/kdev-control/runs/portable-appearance/a1/phone-language.png",
        "simplicity_verdict": "pass",
        "simplicity": "The same section as before with one changed sentence.",
        "visual_verdict": "pass",
        "visual": "The help text wraps inside its card and the menu keeps its size."
      },
      "phone/failed-save": {
        "capture": "~/.cache/kdev-control/runs/portable-appearance/a1/phone-failed-save.png",
        "simplicity_verdict": "pass",
        "simplicity": "One short message, and the menu shows the saved language again.",
        "visual_verdict": "pass",
        "visual": "The message is readable at the top and covers no control in use."
      }
    }
  }
]
```
