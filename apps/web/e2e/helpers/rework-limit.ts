import { expect, type Locator, type Page } from "@playwright/test";
import type { ApiClient } from "./api-client";
import type { SeedData } from "../fixtures/test-base";

export const REWORK_FINDINGS = "The empty list case still fails in formatRow.";
export const REWORK_TITLE = "Fix the table export";

/**
 * Build and Review start their agent on entry and move on when the turn ends.
 * The review agent always sends the task back, so only the limit ends the loop.
 */
export async function createReworkBoard(apiClient: ApiClient, seedData: SeedData, limit: number) {
  const workflow = await apiClient.createWorkflow(seedData.workspaceId, "Rework Board");
  const todo = await apiClient.createWorkflowStep(workflow.id, "Todo", 0);
  const build = await apiClient.createWorkflowStep(workflow.id, "Build", 1);
  const review = await apiClient.createWorkflowStep(workflow.id, "Review", 2);
  const done = await apiClient.createWorkflowStep(workflow.id, "Done", 3);
  const automatic = {
    on_enter: [{ type: "auto_start_agent" }],
    on_turn_complete: [{ type: "move_to_next" }],
  };
  await apiClient.updateWorkflowStep(build.id, {
    prompt: 'e2e:message("built it")',
    rework_limit: limit,
    events: automatic,
  });
  await apiClient.updateWorkflowStep(review.id, {
    prompt: `e2e:mcp:kandev:move_task_kandev(${JSON.stringify({
      task_id: "{task_id}",
      workflow_id: workflow.id,
      workflow_step_id: build.id,
      prompt: REWORK_FINDINGS,
    })})`,
    events: automatic,
  });
  await apiClient.saveUserSettings({
    workspace_id: seedData.workspaceId,
    workflow_filter_id: workflow.id,
    enable_preview_on_click: false,
  });
  const task = await apiClient.createTask(seedData.workspaceId, REWORK_TITLE, {
    workflow_id: workflow.id,
    workflow_step_id: todo.id,
    agent_profile_id: seedData.agentProfileId,
    repository_ids: [seedData.repositoryId],
  });
  return { workflow, task, todo, build, review, done };
}

export type ReworkBoard = Awaited<ReturnType<typeof createReworkBoard>>;

export async function stepOf(apiClient: ApiClient, taskId: string): Promise<string | undefined> {
  return (await apiClient.getTask(taskId)).workflow_step_id;
}

/** A held card shows its reason while the refused turn still runs. */
export async function waitForAgentToRest(apiClient: ApiClient, taskId: string) {
  await expect
    .poll(
      async () => {
        const { sessions } = await apiClient.listTaskSessions(taskId);
        return sessions.length > 0 && sessions.every((s) => s.state === "WAITING_FOR_INPUT");
      },
      { timeout: 30_000, message: "The agent's last turn did not end" },
    )
    .toBe(true);
}

/** From here the review finds nothing, so a task that gets back to it is finished. */
export async function letReviewPass(apiClient: ApiClient, board: ReworkBoard) {
  await apiClient.updateWorkflowStep(board.review.id, { prompt: 'e2e:message("review passed")' });
}

export async function expectReworkNotice(page: Page, rounds: number): Promise<Locator> {
  const notice = page.getByTestId("task-rework-hold");
  await expect(notice).toBeVisible();
  await expect(notice.getByRole("status")).toHaveText(
    `Waiting for you. Sent back to Build ${rounds} times. The limit is reached.`,
  );
  await expect(notice.getByTestId("task-rework-hold-findings")).toHaveText(REWORK_FINDINGS);
  return notice;
}

export async function expectNoSidewaysScroll(page: Page) {
  const width = await page.evaluate(() => ({
    scroll: document.documentElement.scrollWidth,
    client: document.documentElement.clientWidth,
  }));
  expect(width.scroll).toBeLessThanOrEqual(width.client);
}
