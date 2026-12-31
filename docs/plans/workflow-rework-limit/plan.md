---
created: 2026-12-31
status: implemented
requirements:
  - REQ-TASKS-REWORK-LIMIT-001
  - REQ-TASKS-REWORK-LIMIT-002
system_design:
  - ../../specs/tasks/system-design/workflow-rework-limit.md
legacy_specs: []
---

# Implementation Plan: Workflow rework limit

## Overview

First version of [#6513](https://github.com/kdlbs/kandev/issues/6513). A review or test
agent can send a task back with `move_task_kandev`, and nothing ends that loop. Add a
[limit per step](../../specs/tasks/requirements/workflow-rework-limit.md#req-tasks-rework-limit-001-automatic-returns-end-after-a-set-number-of-rounds).
When it is used up, the task stays, says that it waits for a person, and why.

## Scope

### In scope

- `rework_limit` on a workflow step: storage, editor, MCP tools, copy, export, import and sync.
- Counting automatic returns and refusing the next one in the move's transaction.
- The hold with its findings, the badge on the card, the notice on the task page and **Send back**.
- Texts in every supported locale and the public docs.

### Out of scope

- Returns caused by a failed script or failed required checks.
- An Inbox list of held tasks.
- Allowing automatic cycles in the workflow editor.
- Any change to verdicts, completion criteria or the transition ledger.

## Technical approach

**Store.** `recordStepTransition` runs in every transaction that moves a task. It asks
`admitReworkMoveTx` first, which restarts the count for a person, refuses a held task, and
counts a return to a limited step. The new table `task_step_rework` holds the count and the
hold. Old databases get the column and the table on start.

**Callers.** Each place that already handles a refused move also stores the hold with the
findings it has. `move_task_kandev` checks before it defers a move, so the agent hears the
refusal. Both completion paths leave a held task alone.

**Web.** The status summary carries the hold to every open client. The card and the task page
read it from there. The step editor gets one more option.

## Choices that are easy to change

The maintainers have not answered the open questions of #6513 yet. This version uses the
suggestion of the request for each:

| Question | Choice | Where |
| --- | --- | --- |
| Which step has the limit? | The step that is repeated | The key of `task_step_rework` |
| Wait for the hold of #5472? | No. The hold is a task-domain table without Office types | `task_step_rework` |
| Does **Send back** restart the count? | Yes, like a move by hand | `SendBackReworkHold` |
| Is a chat message a decision? | Only when the message itself moves the task. A turn does not record reliably that a person started it | `WithPersonMessage` |
| Release toggle? | No. Nothing changes until a limit is set | None |

## ASCII UI preview

UI-01. A held card on the board, desktop and phone. Covers AC-TASKS-REWORK-LIMIT-002.1.

```text
+------------------------------------------+
| Fix the table export                     |
| [ <- Waiting for you: sent back 3 times ]|
+------------------------------------------+
```

UI-02. The notice above the conversation, desktop. On the phone the button is below the
text. Covers AC-TASKS-REWORK-LIMIT-002.2 and AC-TASKS-REWORK-LIMIT-002.3.

```text
+--------------------------------------------------------------------------+
| Waiting for you. Sent back to Build 3 times.        [ Send back to Build ]|
| The limit is reached.                                                    |
| Last findings                                                            |
| The empty list case still fails in formatRow.                            |
+--------------------------------------------------------------------------+
```

UI-03. The option in the step settings, desktop and phone. Covers
AC-TASKS-REWORK-LIMIT-002.4.

```text
  Limit returns                                             [ 3 ]  x
  After this many returns without you, the task waits for you.
```

Required: the badge and the notice are text and do not depend on color or hover. The button
is at least 44 pixels high on a phone.

## Tests

| Criterion | Evidence |
| --- | --- |
| 001.1 | `rework_test.go` (upgrade of an old database), `rework_limit_test.go` in the workflow models, `workflow_conditions_test.go` |
| 001.2, 001.3, 001.5, 001.6, 001.7 | `rework_test.go` in the task store, `person_test.go` |
| 001.4 | `config_task_rework_limit_test.go`, `rework_limit_test.go` in the orchestrator, `rework_test.go` in the task service |
| 001.5, 001.6 | `rework_limit_test.go` in the orchestrator, for both completion paths, and `message_handlers_blocked_test.go` |
| 002.1 | `rework_hold_test.go`, `kanban-card-regression.test.tsx` |
| 002.2, 002.3 | `rework-hold-notice.test.tsx`, `rework_test.go` in the task service |
| 002.4 | `workflow-step-options-section.test.tsx`, `workflow_step_parity_test.go`, `sqlite_test.go`, `workspace_clone_test.go`, `plugins_workspace_admin_test.go` |

## E2E tests

| Criterion | Test |
| --- | --- |
| 001.3 to 001.7, 002.1 to 002.4 | `workflow-rework-limit.spec.ts` (`chromium`) |
| 002.1 to 002.4 | `mobile-workflow-rework-limit.spec.ts` (`mobile-chrome`) |

The existing browser tests for automatic moves, the step settings and queues run without a
limit and stay as controls.

## Work orders

- [x] [Task 01: Stop automatic returns at a limit](task-01-rework-limit.md)

## Verification results

The [work order](task-01-rework-limit.md#results) passed on SQLite, with 5 new browser tests on
desktop and phone and 30 unchanged ones as controls. No PostgreSQL server was available, so the
PostgreSQL variants of the store tests were skipped and remain for CI.

A restart during the refused turn keeps the hold, but no agent starts after **Send back** until
the session is recovered. A control without a limit behaves the same after a restart during a
turn. The browser test therefore restarts after the turn has ended.

## Risks

- Every step change now runs up to four more small queries. A person's move runs one, and a
  move to a step without a limit runs two.
- With authentication off, an agent that calls the local HTTP API directly counts as a person.
