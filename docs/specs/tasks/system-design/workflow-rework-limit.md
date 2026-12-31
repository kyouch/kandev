---
status: draft
system: tasks
requirements:
  - REQ-TASKS-REWORK-LIMIT-001
  - REQ-TASKS-REWORK-LIMIT-002
created: 2026-12-31
owners:
  - kandev
---
# Workflow Rework Limit System Design

## Purpose and boundaries

The task domain owns the count and the hold. The workflow owns the limit as step data.
The engine does not know either. It proposes a move, and the task repository admits or
refuses it. No verdict or completion criterion is involved.

## Requirement mapping

| Requirement | Design section |
| --- | --- |
| `REQ-TASKS-REWORK-LIMIT-001` | [Data](#data), [Admission](#admission), [Who moved the task](#who-moved-the-task), [Hold](#hold) |
| `REQ-TASKS-REWORK-LIMIT-002` | [Surfaces](#surfaces), [Portability](#portability) |

## Data

`workflow_steps.rework_limit` is an integer with default 0. Both repositories that create
`workflow_steps` add it with an `ADD COLUMN` migration, as for `wip_limit`.

`task_step_rework` has one row for each task and limited step:

| Column | Meaning |
| --- | --- |
| `task_id`, `workflow_step_id` | Primary key. The task reference cascades. The step has no foreign key, as in the transition ledger, so a hold survives the deletion of its step. |
| `rounds` | Automatic returns since a person last moved the task. |
| `held_step_id` | The step the task waits in, or empty. At most one row of a task is held. |
| `held_limit`, `findings`, `held_at` | The limit that applied, the text of the refused return, and when it was refused. |

The count is separate from `task_step_transitions`. The ledger records a move that a chat
message caused as an engine transition by the session, so it cannot tell a person's decision
from an agent's. It also has rows from before a limit was set. The ledger is read only to
find out whether the task has been in the step before.

## Admission

Every step change writes its ledger row through `recordStepTransition`, inside the
transaction that moves the task and after it locked the task row. `admitReworkMoveTx` runs
there first:

1. A person's move deletes the task's rows and is allowed.
2. Any other move fails with `ErrTaskOnReworkHold` while a row is held.
3. A trigger that is not a return, or a target without a limit, is allowed.
4. A target the task has not visited is allowed and does not count.
5. When `rounds` has reached the limit, the move fails with `ReworkLimitError`. Otherwise
   `rounds` grows by one.

A failure rolls the move back, including the count. A return into a full step commits as
queued, and its later promotion changes no step, so it counts once. `queuedPromotionBlocked`
reports a held task as not ready. The pull then goes on to the next task, because an error
would stop it.

## Who moved the task

`steptelemetry.MovedByPerson` decides from the attribution that the ledger already uses.
Moves through MCP carry the workspace owner's identity, so an identity on the request is not
enough. The trigger must be a board, bulk, edit or transfer move with a human actor.

A chat message is marked with `WithPersonMessage` where it is known who wrote it: in the
message handler, and for a queued message by its `queued_by` value. Agent, workflow and
server messages and queued move instructions are not marked. The ledger row stays the same.

A turn does not record who wrote its message: a prompt that an agent sends through MCP carries
the workspace owner's identity too. So when a person asks for a move in chat and the agent then
makes it, the move counts as the agent's.

## Hold

The refused move has rolled back, so `HoldTaskForRework` stores the hold in a second
transaction. It checks again that the task is still in the source step and that the limit is
used up. It keeps the first findings when the task is already held.

| Path | Findings | Behavior |
| --- | --- | --- |
| `move_task_kandev` during a turn | The move instructions | The limit is checked before the move is deferred, so the agent gets the refusal as its answer. |
| Deferred move at turn end | The move instructions | Covers a limit that was used up or lowered in between. The pending move is discarded. |
| Idle, plugin and integration moves | The move instructions | `MoveTaskWithOptions` returns a conflict with the code `task_move_rework_limit`. |
| `on_turn_complete` and other workflow rules | The handoff of the completion signal, else its summary | The turn ends and the session waits for input. |

Both completion paths check the hold before they evaluate a transition. They settle the turn's
delivery, so a restart does not evaluate it again. A completion signal gets the blocked outcome
with the reason `rework_hold`, and `step_complete_kandev` answers `advances: false` while the
task is held. A pull request event on a held task is not retried.

A move to a step with a limit can still be refused, so its `on_exit` actions run after the
commit, as they already do for a completing step.

## Surfaces

The hold publishes `task.updated`. The status summary projector re-reads it on task events
and adds `rework_hold` with the step, the rounds and the time. The findings are not in the
summary, because it goes to every task list. The task page reads them with
`GET /api/v1/tasks/:id/rework-hold`.

`POST /api/v1/tasks/:id/rework-hold/send-back` calls `MoveTaskWithOptions` as a human move
with the findings as entry instructions and the held step as the expected source. It returns
409 when the task has left that step and 404 when there is no hold. A target that starts no
agent and has no session gets the task without the instructions.

## Portability

Workflow export version 6 adds `rework_limit`. It is used only when a step has a limit, so
other exports keep their version. Validation rejects the field in an older version. A plugin
that writes a whole step keeps the stored limit, because its contract does not have the field.

## Failure and recovery

- If storing the hold fails, the move is still refused. The next attempt stores it.
- If reading the hold before a turn completes fails, the turn goes on. The transaction that
  would move the task checks again.
- If the target step was deleted, the hold stays without a step name, and a person moves the
  task by hand.
- The hold is stored while the refused turn still runs. If the backend restarts at that moment,
  the hold stays and the session needs the same recovery as after any interrupted turn. **Send
  back** moves the task, but no agent starts before the session is recovered.
