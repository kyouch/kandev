---
status: draft
system: tasks
created: 2026-12-31
owners:
  - kandev
---
# Workflow Rework Limit Requirements

## Overview

A board can send a task back when a review or test finds a problem. Agents do
this with a move, so nothing ends the loop when they keep disagreeing. A step can
limit how often a task may come back to it without a person. After that the task
waits for a person and says why.

## Terminology

- **Return:** A step change into a step the task has already been in.
- **Person's move:** A board, bulk, edit or transfer move by a human, a session
  approval, or a move caused by a chat message a person wrote. Stopping a turn is
  not a move.
- **Automatic move:** Any other step change that an agent, a workflow rule, a
  plugin or an integration decides.
- **Round:** One automatic return to a step with a limit.
- **Rework hold:** The state of a task that waits for a person after a return was
  refused.

## Requirements

### REQ-TASKS-REWORK-LIMIT-001: Automatic returns end after a set number of rounds

**Intent:** A loop between steps stops by itself instead of spending turns without
anyone noticing.

#### Acceptance criteria

- **AC-TASKS-REWORK-LIMIT-001.1:** A workflow step shall accept a rework limit, a
  whole number from 0. Zero, the default, shall be unlimited. Existing workflows
  and exports shall load with no limit and behave as before.
- **AC-TASKS-REWORK-LIMIT-001.2:** An automatic return to a step with a limit shall
  count as one round of that step, whichever step the task comes from. The first
  visit, a refused move, a queue pull, a restore, and attaching or transferring a
  task shall not count. A return that waits for a WIP slot shall count once.
- **AC-TASKS-REWORK-LIMIT-001.3:** With a limit of N, the system shall carry out N
  rounds. It shall refuse the next automatic return in the transaction that would
  move the task, so that the task stays in its step.
- **AC-TASKS-REWORK-LIMIT-001.4:** A refused return shall put the task on hold and
  keep the findings that were meant for the target step. An agent that asks for the
  return shall be told in the same call that the limit is reached, that a person
  decides, and that it must not signal completion instead.
- **AC-TASKS-REWORK-LIMIT-001.5:** While a task is on hold, only a person's move
  shall change its step. A completion signal, the end or the cancellation of a turn,
  another automatic move, and a queue pull shall leave it in place. A held task shall
  not keep other tasks from being pulled.
- **AC-TASKS-REWORK-LIMIT-001.6:** A person's move shall end the hold and restart
  the count of every step for that task. An agent's move, a new session and a
  context reset shall not.
- **AC-TASKS-REWORK-LIMIT-001.7:** The count, the hold and its findings shall survive
  a restart. Changing the limit shall apply to later returns and shall not end a hold.

### REQ-TASKS-REWORK-LIMIT-002: A person sees why a task waits and decides

**Intent:** The person who has to decide finds the task and the reason without
reading the conversation.

#### Acceptance criteria

- **AC-TASKS-REWORK-LIMIT-002.1:** The card of a held task shall say in text that it
  waits for a person and how often it was sent back, on desktop and phone. It shall
  appear and disappear without a reload.
- **AC-TASKS-REWORK-LIMIT-002.2:** The task page shall name the step, the number of
  rounds and the last findings, on desktop and phone. A failed read of the findings
  shall not hide the reason.
- **AC-TASKS-REWORK-LIMIT-002.3:** **Send back** shall carry out the refused return
  as a person's move and hand the saved findings to the target step. It shall act
  only while the task is still on that hold. It shall not be offered when the target
  step no longer exists.
- **AC-TASKS-REWORK-LIMIT-002.4:** The limit shall be editable in the step settings
  on desktop and phone and through the workflow MCP tools. Copying, export, import
  and sync shall keep it. An export with a limit shall use a format version that
  older installations reject. A plugin that does not know the field shall not clear it.

## Exclusions

- Deciding whether a review passed. The agent that owns the step still decides, and an
  agent verdict still never moves a task.
- Returns caused by a failed script or failed required checks.
- A list of held tasks in the Inbox.
- Allowing an automatic cycle in the workflow editor when a step in it has a limit.
- Completion criteria. A task with criteria keeps its own rework rules.

With authentication off, an agent that calls the local HTTP API directly cannot be
told from a person. Such a move counts as a person's move.
