import { expect, test } from "../../fixtures/test-base";
import {
  createReworkBoard,
  expectReworkNotice,
  letReviewPass,
  REWORK_FINDINGS,
  REWORK_TITLE,
  stepOf,
  waitForAgentToRest,
} from "../../helpers/rework-limit";
import { KanbanPage } from "../../pages/kanban-page";
import { SessionPage } from "../../pages/session-page";
import { WorkflowSettingsPage } from "../../pages/workflow-settings-page";

const HELD_TEXT = "Waiting for you: sent back 2 times";

// @covers AC-TASKS-REWORK-LIMIT-001.3, AC-TASKS-REWORK-LIMIT-001.4, AC-TASKS-REWORK-LIMIT-001.5
// @covers AC-TASKS-REWORK-LIMIT-002.1, AC-TASKS-REWORK-LIMIT-002.2, AC-TASKS-REWORK-LIMIT-002.3
test("a review loop stops at the limit, survives a restart, and goes on when sent back", async ({
  testPage,
  apiClient,
  backend,
  seedData,
  prCapture,
}) => {
  test.setTimeout(180_000);
  const board = await createReworkBoard(apiClient, seedData, 2);
  const kanban = new KanbanPage(testPage);
  await kanban.goto();
  await apiClient.moveTask(board.task.id, board.workflow.id, board.build.id);

  const held = kanban.taskCardInColumn(REWORK_TITLE, board.review.id);
  const badge = held.getByTestId("kanban-card-rework-hold-badge");
  await expect(badge).toHaveText(HELD_TEXT, { timeout: 90_000 });
  await prCapture.screenshot("rework-limit-board", {
    caption: "Desktop board: the card stays in Review and says that it waits for a person.",
  });

  await waitForAgentToRest(apiClient, board.task.id);
  await backend.restart();
  await testPage.reload();
  await expect(badge).toHaveText(HELD_TEXT);
  expect(await stepOf(apiClient, board.task.id)).toBe(board.review.id);

  await held.click();
  const session = new SessionPage(testPage);
  await session.waitForLoad();
  const notice = await expectReworkNotice(testPage, 2);
  await prCapture.screenshot("rework-limit-task", {
    caption: "Desktop task page: the reason, the last findings and the way back.",
  });

  await letReviewPass(apiClient, board);
  await notice.getByRole("button", { name: "Send back to Build" }).click();
  await expect(notice).toHaveCount(0);
  await expect
    .poll(() => stepOf(apiClient, board.task.id), { timeout: 60_000 })
    .toBe(board.done.id);
  await expect(session.activeChat().getByText(REWORK_FINDINGS).last()).toBeVisible();
});

// @covers AC-TASKS-REWORK-LIMIT-001.6
test("moving a held card by hand ends the wait and starts the count again", async ({
  testPage,
  apiClient,
  seedData,
}) => {
  test.setTimeout(120_000);
  const board = await createReworkBoard(apiClient, seedData, 1);
  const kanban = new KanbanPage(testPage);
  await kanban.goto();
  await apiClient.moveTask(board.task.id, board.workflow.id, board.build.id);
  const badge = testPage.getByTestId("kanban-card-rework-hold-badge");
  await expect(badge).toHaveText("Waiting for you: sent back 1 time", { timeout: 60_000 });

  await apiClient.moveTask(board.task.id, board.workflow.id, board.todo.id);
  await expect(kanban.taskCardInColumn(REWORK_TITLE, board.todo.id)).toBeVisible();
  await expect(badge).toHaveCount(0);

  await apiClient.moveTask(board.task.id, board.workflow.id, board.build.id);
  await expect(badge).toHaveText("Waiting for you: sent back 1 time", { timeout: 60_000 });
});

// @covers AC-TASKS-REWORK-LIMIT-002.4
test("the return limit is set in the step editor", async ({
  testPage,
  apiClient,
  seedData,
  prCapture,
}) => {
  const workflow = await apiClient.createWorkflow(seedData.workspaceId, "Return Limit Settings");
  const build = await apiClient.createWorkflowStep(workflow.id, "Build", 0);
  await apiClient.createWorkflowStep(workflow.id, "Review", 1);
  const page = new WorkflowSettingsPage(testPage);
  await page.goto(seedData.workspaceId);
  const card = await page.findWorkflowCard("Return Limit Settings");
  await page.addStepOption(card, "Build", "rework-limit");
  const input = card.getByTestId(`${build.id}-rework-limit-input`);
  await expect(input).toHaveValue("3");
  await input.fill("4");
  await prCapture.screenshot("rework-limit-settings", {
    caption: "Desktop step editor with the return limit.",
  });
  await page.saveChanges();
  const saved = (await apiClient.listWorkflowSteps(workflow.id)).steps;
  expect(saved.find((step) => step.id === build.id)).toMatchObject({ rework_limit: 4 });
});
