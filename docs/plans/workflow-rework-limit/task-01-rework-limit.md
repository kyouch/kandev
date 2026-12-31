---
id: "01-rework-limit"
specification_version: 1
title: "Stop automatic returns at a limit"
status: done
wave: 1
depends_on: []
finishes_after: []
plan: "plan.md"
requirements:
  - REQ-TASKS-REWORK-LIMIT-001
  - REQ-TASKS-REWORK-LIMIT-002
acceptance_criteria:
  - AC-TASKS-REWORK-LIMIT-001.1
  - AC-TASKS-REWORK-LIMIT-001.2
  - AC-TASKS-REWORK-LIMIT-001.3
  - AC-TASKS-REWORK-LIMIT-001.4
  - AC-TASKS-REWORK-LIMIT-001.5
  - AC-TASKS-REWORK-LIMIT-001.6
  - AC-TASKS-REWORK-LIMIT-001.7
  - AC-TASKS-REWORK-LIMIT-002.1
  - AC-TASKS-REWORK-LIMIT-002.2
  - AC-TASKS-REWORK-LIMIT-002.3
  - AC-TASKS-REWORK-LIMIT-002.4
system_design:
  - ../../specs/tasks/system-design/workflow-rework-limit.md
---

# Task 01: Stop automatic returns at a limit

## Summary

A workflow step can limit how often a task comes back to it without a person. The next
return is refused. The task stays, its card and page say why, and a person sends it back or
moves it.

## In scope

- `rework_limit` on a step, in storage, the editor, the MCP tools, copy, export, import and sync.
- Counting and refusing in the move's transaction, the hold, and both completion paths.
- The card badge, the notice on the task page and **Send back**.
- Texts in every supported locale, and paragraphs in `docs/public/tasks-and-workflows.md` and
  `docs/public/workflow-import-export.md`.

## Out of scope

- Returns caused by failed scripts or checks, an Inbox list, and automatic cycles in the editor.
- Verdicts, completion criteria and the transition ledger.

## Acceptance

- Without a limit, moves, exports and existing databases behave as before.
- With a limit of N, the task returns N times and then waits, also after a restart.
- Only a person ends the wait, and the count starts again.

## ASCII UI preview

See the [full preview](plan.md#ascii-ui-preview). UI-01 covers AC-TASKS-REWORK-LIMIT-002.1.
UI-02 covers AC-TASKS-REWORK-LIMIT-002.2 and AC-TASKS-REWORK-LIMIT-002.3. UI-03 covers
AC-TASKS-REWORK-LIMIT-002.4.

```text
UI-01, desktop and phone
| Fix the table export                     |
| [ <- Waiting for you: sent back 3 times ]|

UI-02, desktop. On the phone the button is below the text
| Waiting for you. Sent back to Build 3 times.        [ Send back to Build ]|
| The limit is reached.                                                    |
| Last findings                                                            |
| The empty list case still fails in formatRow.                            |

UI-03, desktop and phone
  Limit returns                                             [ 3 ]  x
  After this many returns without you, the task waits for you.
```

## Scenarios

```json
{
  "version": 1,
  "inputs": [
    "apps/backend/internal/backendapp/boot_state_mappers.go",
    "apps/backend/internal/backendapp/gateway.go",
    "apps/backend/internal/backendapp/plugins_workspace_admin.go",
    "apps/backend/internal/backendapp/plugins_workspace_admin_test.go",
    "apps/backend/internal/backendapp/sso_upgrade_candidate_schema_test.go",
    "apps/backend/internal/mcp/handlers/config_task_handlers.go",
    "apps/backend/internal/mcp/handlers/config_task_rework_limit_test.go",
    "apps/backend/internal/mcp/handlers/config_workflow_handlers.go",
    "apps/backend/internal/mcp/handlers/handlers.go",
    "apps/backend/internal/mcp/handlers/workflow_step_parity_test.go",
    "apps/backend/internal/mcp/server/config_handlers.go",
    "apps/backend/internal/orchestrator/event_handlers_agent.go",
    "apps/backend/internal/orchestrator/event_handlers_github_pr_workflow.go",
    "apps/backend/internal/orchestrator/event_handlers_workflow.go",
    "apps/backend/internal/orchestrator/queue_send_now_claim.go",
    "apps/backend/internal/orchestrator/rework_limit.go",
    "apps/backend/internal/orchestrator/rework_limit_test.go",
    "apps/backend/internal/orchestrator/step_completion_receipt.go",
    "apps/backend/internal/persistence/requiredstores/catalog.go",
    "apps/backend/internal/persistence/storeconformance/testdata/upgrades/v0.93.0/manifest.json",
    "apps/backend/internal/settingscatalog/defaults.go",
    "apps/backend/internal/steptelemetry/person_test.go",
    "apps/backend/internal/steptelemetry/steptelemetry.go",
    "apps/backend/internal/task/dto/converters.go",
    "apps/backend/internal/task/dto/converters_test.go",
    "apps/backend/internal/task/dto/dto.go",
    "apps/backend/internal/task/handlers/errors.go",
    "apps/backend/internal/task/handlers/message_handlers.go",
    "apps/backend/internal/task/handlers/message_handlers_blocked_test.go",
    "apps/backend/internal/task/handlers/rework_hold.go",
    "apps/backend/internal/task/handlers/task_handlers.go",
    "apps/backend/internal/task/models/rework.go",
    "apps/backend/internal/task/models/step_completion_outcomes.go",
    "apps/backend/internal/task/repository/interface.go",
    "apps/backend/internal/task/repository/sqlite/base_migrations.go",
    "apps/backend/internal/task/repository/sqlite/base_schema.go",
    "apps/backend/internal/task/repository/sqlite/rework.go",
    "apps/backend/internal/task/repository/sqlite/rework_test.go",
    "apps/backend/internal/task/repository/sqlite/step_transitions.go",
    "apps/backend/internal/task/repository/sqlite/task.go",
    "apps/backend/internal/task/repository/sqlite/workspace_bootstrap.go",
    "apps/backend/internal/task/service/rework.go",
    "apps/backend/internal/task/service/rework_test.go",
    "apps/backend/internal/task/service/service_workflow.go",
    "apps/backend/internal/task/statussummary/model.go",
    "apps/backend/internal/task/statussummary/projector.go",
    "apps/backend/internal/task/statussummary/projector_derive.go",
    "apps/backend/internal/task/statussummary/projector_events.go",
    "apps/backend/internal/task/statussummary/rework_hold.go",
    "apps/backend/internal/task/statussummary/rework_hold_test.go",
    "apps/backend/internal/workflow/controller/controller.go",
    "apps/backend/internal/workflow/handlers/handlers.go",
    "apps/backend/internal/workflow/handlers/start_selection_test.go",
    "apps/backend/internal/workflow/models/export.go",
    "apps/backend/internal/workflow/models/models.go",
    "apps/backend/internal/workflow/models/rework_limit.go",
    "apps/backend/internal/workflow/models/rework_limit_test.go",
    "apps/backend/internal/workflow/repository/sqlite.go",
    "apps/backend/internal/workflow/repository/sqlite_test.go",
    "apps/backend/internal/workflow/repository/workflow_conditions_test.go",
    "apps/backend/internal/workflow/repository/workspace_clone.go",
    "apps/backend/internal/workflow/repository/workspace_clone_test.go",
    "apps/backend/internal/workflow/service/service.go",
    "apps/backend/internal/workflow/service/sync_apply.go",
    "apps/backend/internal/workflow/stepevents/stepevents.go",
    "apps/backend/internal/workflow/stepevents/stepevents_test.go",
    "apps/web/app/actions/workspaces.test.ts",
    "apps/web/app/actions/workspaces.ts",
    "apps/web/app/settings/workspace/use-workflow-creation.ts",
    "apps/web/app/settings/workspace/workflow-duplication.test.ts",
    "apps/web/app/settings/workspace/workflow-duplication.ts",
    "apps/web/components/kanban-card-regression.test.tsx",
    "apps/web/components/kanban-card-status-strip.tsx",
    "apps/web/components/settings/workflow-dirty-state.test.ts",
    "apps/web/components/settings/workflow-step-card-details.ts",
    "apps/web/components/settings/workflow-step-cards.test.tsx",
    "apps/web/components/settings/workflow-step-draft-equality.ts",
    "apps/web/components/settings/workflow-step-equality.ts",
    "apps/web/components/settings/workflow-step-option-controls.tsx",
    "apps/web/components/settings/workflow-step-options-section.test.tsx",
    "apps/web/components/settings/workflow-step-options.ts",
    "apps/web/components/task/mobile/session-mobile-layout.tsx",
    "apps/web/components/task/rework-hold-notice.test.tsx",
    "apps/web/components/task/rework-hold-notice.tsx",
    "apps/web/components/task/task-chat-panel.tsx",
    "apps/web/e2e/helpers/api-client.ts",
    "apps/web/e2e/helpers/rework-limit.ts",
    "apps/web/e2e/pages/workflow-settings-page.ts",
    "apps/web/e2e/tests/workflow/mobile-workflow-rework-limit.spec.ts",
    "apps/web/e2e/tests/workflow/workflow-rework-limit.spec.ts",
    "apps/web/lib/api/domains/rework-hold-api.ts",
    "apps/web/lib/api/domains/workflow-api.ts",
    "apps/web/lib/browser-demo/workflow-runtime.ts",
    "apps/web/lib/browser-demo/workflow-transfer.ts",
    "apps/web/lib/settings-discovery/contract.generated.json",
    "apps/web/lib/types/backend.ts",
    "apps/web/lib/types/http.ts",
    "apps/web/lib/types/task-status-summary.ts",
    "apps/web/src/locales/en/kanban.json",
    "apps/web/src/locales/en/task.json",
    "apps/web/src/locales/en/workflows.json",
    "apps/web/src/locales/fr/kanban.json",
    "apps/web/src/locales/fr/task.json",
    "apps/web/src/locales/fr/workflows.json",
    "apps/web/src/locales/ja/kanban.json",
    "apps/web/src/locales/ja/task.json",
    "apps/web/src/locales/ja/workflows.json",
    "apps/web/src/locales/ko/kanban.json",
    "apps/web/src/locales/ko/task.json",
    "apps/web/src/locales/ko/workflows.json",
    "apps/web/src/locales/pseudo/kanban.json",
    "apps/web/src/locales/pseudo/task.json",
    "apps/web/src/locales/pseudo/workflows.json",
    "apps/web/src/locales/pt-pt/kanban.json",
    "apps/web/src/locales/pt-pt/task.json",
    "apps/web/src/locales/pt-pt/workflows.json",
    "apps/web/src/locales/zh-cn/kanban.json",
    "apps/web/src/locales/zh-cn/task.json",
    "apps/web/src/locales/zh-cn/workflows.json",
    "apps/web/src/locales/zh-hk/kanban.json",
    "apps/web/src/locales/zh-hk/task.json",
    "apps/web/src/locales/zh-hk/workflows.json",
    "apps/web/src/locales/zh-tw/kanban.json",
    "apps/web/src/locales/zh-tw/task.json",
    "apps/web/src/locales/zh-tw/workflows.json",
    "docs/public/tasks-and-workflows.md",
    "docs/public/workflow-import-export.md"
  ],
  "scenarios": [
    {
      "id": "count-and-refuse",
      "ac": [
        "AC-TASKS-REWORK-LIMIT-001.1",
        "AC-TASKS-REWORK-LIMIT-001.2",
        "AC-TASKS-REWORK-LIMIT-001.3",
        "AC-TASKS-REWORK-LIMIT-001.5",
        "AC-TASKS-REWORK-LIMIT-001.6",
        "AC-TASKS-REWORK-LIMIT-001.7"
      ],
      "owner": "01-rework-limit",
      "setup": "A task on Build, Review and Test, with no limit and with a limit on Build. An old database without the column and the table.",
      "action": "Move the task as an agent, the engine, a plugin, a queue pull and a person. Open the old database, and open a database again that has a held task.",
      "expected": "Returns from Review and Test share one count. The return over the limit changes neither the step nor the ledger. Only a person's move ends a hold and restarts the count. A slot wait counts once. The old database loads without a limit, and the hold survives.",
      "check": "Run the Go tests of the task store, the workflow packages, steptelemetry and the store conformance package.",
      "surfaces": []
    },
    {
      "id": "every-path-respects-the-hold",
      "ac": [
        "AC-TASKS-REWORK-LIMIT-001.4",
        "AC-TASKS-REWORK-LIMIT-001.5",
        "AC-TASKS-REWORK-LIMIT-001.6",
        "AC-TASKS-REWORK-LIMIT-002.3",
        "AC-TASKS-REWORK-LIMIT-002.4"
      ],
      "owner": "01-rework-limit",
      "setup": "A task whose returns to Build are used up, with a running and with an idle session, on both completion paths.",
      "action": "Return it with move_task_kandev, with a deferred move and at the end of a turn. Signal completion on it. Send it back.",
      "expected": "The agent is told at once that a person decides. The findings are kept. Completion is blocked with the reason rework_hold and the turn is settled. Send back delivers the findings once.",
      "check": "Run the Go tests of the MCP handlers, the orchestrator, the task service, the task handlers and the status summary.",
      "surfaces": []
    },
    {
      "id": "loop-ends-and-a-person-decides",
      "ac": [
        "AC-TASKS-REWORK-LIMIT-001.3",
        "AC-TASKS-REWORK-LIMIT-001.6",
        "AC-TASKS-REWORK-LIMIT-001.7",
        "AC-TASKS-REWORK-LIMIT-002.1",
        "AC-TASKS-REWORK-LIMIT-002.2",
        "AC-TASKS-REWORK-LIMIT-002.3",
        "AC-TASKS-REWORK-LIMIT-002.4"
      ],
      "owner": "01-rework-limit",
      "setup": "A board where the review agent always sends the task back, with a limit on Build, on desktop and on the emulated phone.",
      "action": "Start the task, wait for the hold, restart the backend, read the reason, send the task back, and set a limit in the step editor.",
      "expected": "UI-01, UI-02 and UI-03 are shown. The loop stops at the limit without a reload, survives the restart, and goes on after Send back.",
      "check": "Run workflow-rework-limit.spec.ts and mobile-workflow-rework-limit.spec.ts, with the browser tests for automatic moves, step settings and queues as controls. Inspect the captures against the preview and the shared UI review.",
      "surfaces": [
        "desktop/board",
        "desktop/task",
        "desktop/settings",
        "phone/board",
        "phone/task"
      ]
    }
  ]
}
```

## Verification

Run from the repository root.

```bash
(cd apps/backend && go test -trimpath ./internal/workflow/... ./internal/settingscatalog/... ./internal/steptelemetry ./internal/task/dto ./internal/task/statussummary ./internal/task/handlers ./internal/persistence/...)
(cd apps/backend && go test -trimpath -run "Rework|Transition|Promotion|CompletingStep|MoveTask" ./internal/task/repository/sqlite ./internal/task/service ./internal/mcp/... ./internal/orchestrator)
(cd apps/backend && go run ./cmd/sqlguard ./internal && go run ./cmd/settings-catalog --check)
(cd apps/web && TZ=UTC pnpm exec vitest run components/task/rework-hold-notice.test.tsx components/kanban-card-regression.test.tsx components/settings app/actions app/settings/workspace lib/browser-demo lib/workflows lib/ssr)
(cd apps/web && pnpm run typecheck && pnpm run lint && pnpm run i18n:check)
(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project chromium e2e/tests/workflow/workflow-rework-limit.spec.ts -- --retries=0)
(cd apps/web && CAPTURE_PR_ASSETS=1 pnpm e2e:run --host --reuse-build --project mobile-chrome e2e/tests/workflow/mobile-workflow-rework-limit.spec.ts -- --retries=0)
(cd apps/web && pnpm e2e:run --host --reuse-build --project chromium e2e/tests/workflow/workflow-auto-advance.spec.ts e2e/tests/workflow/workflow-settings.spec.ts e2e/tests/kanban/wip-overflow-queue.spec.ts -- --retries=0)
git diff --check
```

## Files likely touched

- The files in the scenario inputs.

## Dependencies

None.

## Risks

- The check runs in every transaction that moves a task. Without a limit it reads one hold and
  one limit by key.

## Parallelism

`sequential`

## Inputs

- [Requirement](../../specs/tasks/requirements/workflow-rework-limit.md) and
  [design](../../specs/tasks/system-design/workflow-rework-limit.md).
- `apps/backend/internal/task/repository/sqlite/step_transitions.go`: the one place that every move passes.
- `apps/web/components/task/workflow-completion-status.tsx`: the pattern for the notice.

## Results

```json
[
  {
    "id": "count-and-refuse",
    "attempt": 1,
    "revision": "2563a8c89",
    "digest": "d36294fa07ad249e45402bd49375c5b8db3f9e453e3af1c84105e7fd9c5bef02",
    "observed": "The task store, workflow, steptelemetry, settings catalog and store conformance tests passed on SQLite. No PostgreSQL server was available, so the PostgreSQL variants were skipped.",
    "evidence": [
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-small.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-store.log"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-small.log": "f41133daa843224c89694780d48a3e743035c67b83cf6ddf53d7d971cc22819d",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-store.log": "3ebf05ca140f9b0b45986854de9d7bd942e55de15f582c2064e82117dd068661"
    },
    "verdict": "pass"
  },
  {
    "id": "every-path-respects-the-hold",
    "attempt": 1,
    "revision": "2563a8c89",
    "digest": "d36294fa07ad249e45402bd49375c5b8db3f9e453e3af1c84105e7fd9c5bef02",
    "observed": "The MCP, orchestrator, task service, task handler and status summary tests passed for both completion paths.",
    "evidence": [
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-small.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-store.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-service.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-orch.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-backendapp.log"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-backendapp.log": "a2c9e85bbf498206f49540092e896b312672cf2277a87d4d2d8336d8fad8bb9c",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-orch.log": "45fa927e69bc17317833bf7290ab58d4bc55763b3b63fa82a60d76e6a58d581f",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-service.log": "249f81eb398a3ed92af6e9a574a325cdb0223a226131315e3e3224b7bca3f57a",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-small.log": "f41133daa843224c89694780d48a3e743035c67b83cf6ddf53d7d971cc22819d",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/go-store.log": "3ebf05ca140f9b0b45986854de9d7bd942e55de15f582c2064e82117dd068661"
    },
    "verdict": "pass"
  },
  {
    "id": "loop-ends-and-a-person-decides",
    "attempt": 1,
    "revision": "2563a8c89",
    "digest": "d36294fa07ad249e45402bd49375c5b8db3f9e453e3af1c84105e7fd9c5bef02",
    "observed": "3 desktop and 2 phone browser tests passed, and 30 unchanged browser tests for automatic moves, step settings and queues. The loop also stopped, went on after Send back by keyboard and stopped again in a hand test in the light and dark theme.",
    "evidence": [
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-desktop.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-phone.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-control.log",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/hand/hand.log"
    ],
    "sha256": {
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-control.log": "95d1313433080c8ba6fefd52e88eca2ada728d760b72ab1e230ae6d4fb272ec0",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-desktop.log": "910663a42a244fe7473de8a14861dcd6dabf36a845bdfd77cf9642a5c154e147",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/e2e-phone.log": "d7951bf01804d6971872a27583f54360306793e761d95162b1cbb972fe59194f",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/hand/hand.log": "91629f68d019caef8d4147d2ea5878111151a8462996ff30454fc5281d0a64f7",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-board.png": "56963addd6d2d52e8387e62c6b0a578c7e564b77b9c15b7e13e8f525d376b86b",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-settings.png": "1ff1433f3466d926ff7b3a5f5d147b5779b28bdb62efc11c7e6ede7362435f96",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-task.png": "7da1e0e6c4558911ea522f58423bde8b477daa71397f08d279a23f496a2526d2",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/public/phone-board.png": "024a00a6990949b52843a8c47903ff1d6d478becc2cb8b0104a141cd67db5b5d",
      "~/.cache/kdev-control/runs/step-rework-limit/a1/public/phone-task.png": "2ef42d5a06612113777e650d675c8da4a1f6c82a0075d74e9384bedeb181c3aa"
    },
    "verdict": "pass",
    "review": {
      "desktop/board": {
        "capture": "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-board.png",
        "simplicity": "One badge on the card, no new column or icon to learn.",
        "visual": "UI-01. Two balanced lines in the narrow column, readable in the light and dark theme.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/task": {
        "capture": "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-task.png",
        "simplicity": "One notice with the reason, the last findings and one button.",
        "visual": "UI-02. The button is beside the text and visible in both themes. Long findings scroll.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "desktop/settings": {
        "capture": "~/.cache/kdev-control/runs/step-rework-limit/a1/public/desktop-settings.png",
        "simplicity": "One number in the existing list of step settings.",
        "visual": "UI-03. The row lines up with the other step settings.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "phone/board": {
        "capture": "~/.cache/kdev-control/runs/step-rework-limit/a1/public/phone-board.png",
        "simplicity": "The same badge as on desktop.",
        "visual": "UI-01. One line, no sideways scroll.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      },
      "phone/task": {
        "capture": "~/.cache/kdev-control/runs/step-rework-limit/a1/public/phone-task.png",
        "simplicity": "The same notice as on desktop.",
        "visual": "UI-02. The button is below the text and at least 44 pixels high, no sideways scroll.",
        "simplicity_verdict": "pass",
        "visual_verdict": "pass"
      }
    }
  }
]
```
