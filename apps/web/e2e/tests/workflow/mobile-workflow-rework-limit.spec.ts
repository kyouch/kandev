import { expect, test } from "../../fixtures/test-base";
import {
  createReworkBoard,
  expectNoSidewaysScroll,
  expectReworkNotice,
  letReviewPass,
  stepOf,
} from "../../helpers/rework-limit";
import { MobileKanbanPage } from "../../pages/mobile-kanban-page";
import { WorkflowSettingsPage } from "../../pages/workflow-settings-page";

// @covers AC-TASKS-REWORK-LIMIT-002.1, AC-TASKS-REWORK-LIMIT-002.2, AC-TASKS-REWORK-LIMIT-002.3
test("a held task explains itself on the phone and can be sent back there", async ({
  testPage,
  apiClient,
  seedData,
  prCapture,
}) => {
  test.setTimeout(150_000);
  const board = await createReworkBoard(apiClient, seedData, 2);
  await apiClient.moveTask(board.task.id, board.workflow.id, board.build.id);
  await expect
    .poll(
      async () =>
        (await apiClient.rawRequest("GET", `/api/v1/tasks/${board.task.id}/rework-hold`)).status,
      {
        timeout: 90_000,
      },
    )
    .toBe(200);

  const mobile = new MobileKanbanPage(testPage);
  await mobile.goto();
  await mobile.boardNavigator.click();
  await testPage.getByTestId("column-tab-2").tap();
  const card = mobile.taskCard(board.task.id);
  await expect(card.getByTestId("kanban-card-rework-hold-badge")).toHaveText(
    "Waiting for you: sent back 2 times",
  );
  await expectNoSidewaysScroll(testPage);
  await prCapture.screenshot("mobile-rework-limit-board", {
    caption: "Phone board: the reason is written on the card.",
  });

  await testPage.goto(`/t/${board.task.id}`);
  const notice = await expectReworkNotice(testPage, 2);
  const sendBack = notice.getByRole("button", { name: "Send back to Build" });
  const box = await sendBack.boundingBox();
  expect(box?.height).toBeGreaterThanOrEqual(44);
  await expectNoSidewaysScroll(testPage);
  await prCapture.screenshot("mobile-rework-limit-task", {
    caption: "Phone task page: the reason, the last findings and the way back.",
  });

  await letReviewPass(apiClient, board);
  await sendBack.tap();
  await expect(notice).toHaveCount(0);
  await expect
    .poll(() => stepOf(apiClient, board.task.id), { timeout: 60_000 })
    .toBe(board.done.id);
});

// @covers AC-TASKS-REWORK-LIMIT-002.4
test("the return limit is set in the step editor on the phone", async ({
  testPage,
  apiClient,
  seedData,
}) => {
  const workflow = await apiClient.createWorkflow(seedData.workspaceId, "Phone Return Limit");
  const build = await apiClient.createWorkflowStep(workflow.id, "Build", 0);
  await apiClient.createWorkflowStep(workflow.id, "Review", 1);
  const page = new WorkflowSettingsPage(testPage);
  await page.goto(seedData.workspaceId);
  const card = await page.findWorkflowCard("Phone Return Limit");
  await page.addStepOption(card, "Build", "rework-limit", true);
  await card.getByTestId(`${build.id}-rework-limit-input`).fill("2");
  await expectNoSidewaysScroll(testPage);
  await page.saveChanges(true);
  const saved = (await apiClient.listWorkflowSteps(workflow.id)).steps;
  expect(saved.find((step) => step.id === build.id)).toMatchObject({ rework_limit: 2 });
});
