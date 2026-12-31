import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { getReworkHold, sendBackReworkHold } from "@/lib/api/domains/rework-hold-api";
import type { TaskStatusSummaryReworkHold } from "@/lib/types/task-status-summary";
import { ReworkHoldNotice } from "./rework-hold-notice";

vi.mock("@/lib/api/domains/rework-hold-api", () => ({
  getReworkHold: vi.fn(),
  sendBackReworkHold: vi.fn(),
}));

const readHold = vi.mocked(getReworkHold);
const sendBack = vi.mocked(sendBackReworkHold);
const SEND_BACK = { name: "Send back to Build" };
const FINDINGS = "The race in save() is still there.";

function hold(overrides: Partial<TaskStatusSummaryReworkHold> = {}): TaskStatusSummaryReworkHold {
  return {
    target_step_id: "build",
    target_step: "Build",
    rounds: 3,
    held_at: "2026-01-02T03:04:05Z",
    ...overrides,
  };
}

function details(findings: string) {
  return {
    target_step_id: "build",
    target_step: "Build",
    workflow_id: "wf",
    limit: 3,
    findings,
    held_at: "2026-01-02T03:04:05Z",
  };
}

beforeEach(() => {
  readHold.mockResolvedValue(details(FINDINGS));
  sendBack.mockResolvedValue({});
});

afterEach(() => {
  cleanup();
  vi.clearAllMocks();
});

// @covers AC-TASKS-REWORK-LIMIT-002.2
describe("ReworkHoldNotice", () => {
  it("renders nothing and reads nothing while the task is not held", () => {
    const { container } = render(<ReworkHoldNotice taskId="task" hold={null} />);
    expect(container.textContent).toBe("");
    expect(readHold).not.toHaveBeenCalled();
  });

  it("says why the task waits and shows the last findings", async () => {
    render(<ReworkHoldNotice taskId="task" hold={hold()} />);
    expect(screen.getByRole("status").textContent).toBe(
      "Waiting for you. Sent back to Build 3 times. The limit is reached.",
    );
    expect(await screen.findByText(FINDINGS)).toBeTruthy();
  });

  it("keeps the reason and the button when the findings cannot be read", async () => {
    readHold.mockRejectedValue(new Error("offline"));
    render(<ReworkHoldNotice taskId="task" hold={hold({ rounds: 1 })} />);
    expect(screen.getByRole("status").textContent).toContain("Sent back to Build 1 time.");
    await waitFor(() => expect(readHold).toHaveBeenCalled());
    expect(screen.queryByText("Last findings")).toBeNull();
    expect(screen.getByRole("button", SEND_BACK)).toBeTruthy();
  });

  it("offers no return to a step that no longer exists", () => {
    render(<ReworkHoldNotice taskId="task" hold={hold({ target_step: undefined })} />);
    expect(screen.getByRole("status").textContent).toContain("Sent back 3 times.");
    expect(screen.queryByRole("button")).toBeNull();
  });

  // @covers AC-TASKS-REWORK-LIMIT-002.3
  it("sends the task back once and reports a failure", async () => {
    let fail: (reason: Error) => void = () => undefined;
    sendBack.mockReturnValueOnce(new Promise((_, reject) => (fail = reject)));
    render(<ReworkHoldNotice taskId="task" hold={hold()} />);
    const button = screen.getByRole("button", SEND_BACK) as HTMLButtonElement;
    fireEvent.click(button);
    fireEvent.click(button);
    expect(sendBack).toHaveBeenCalledTimes(1);
    expect(button.disabled).toBe(true);

    fail(new Error("conflict"));
    expect((await screen.findByRole("alert")).textContent).toBe(
      "Could not send the task back. Try again.",
    );
    fireEvent.click(button);
    await waitFor(() => expect(screen.queryByRole("alert")).toBeNull());
    expect(sendBack).toHaveBeenCalledTimes(2);
  });

  it("reads the findings again for a later hold and never shows the old ones", async () => {
    const view = render(<ReworkHoldNotice taskId="task" hold={hold()} />);
    await screen.findByText(FINDINGS);
    readHold.mockResolvedValue(details("Now the test times out."));
    view.rerender(
      <ReworkHoldNotice taskId="task" hold={hold({ held_at: "2026-01-03T00:00:00Z" })} />,
    );
    expect(screen.queryByText(FINDINGS)).toBeNull();
    expect(await screen.findByText("Now the test times out.")).toBeTruthy();
  });
});
