import { fetchJson, type ApiRequestOptions } from "../client";

export type ReworkHold = {
  target_step_id: string;
  target_step: string;
  workflow_id: string;
  limit: number;
  findings?: string;
  held_at: string;
};

function taskPath(taskId: string): string {
  return `/api/v1/tasks/${encodeURIComponent(taskId)}/rework-hold`;
}

export function getReworkHold(taskId: string, options?: ApiRequestOptions): Promise<ReworkHold> {
  return fetchJson<ReworkHold>(taskPath(taskId), options);
}

export function sendBackReworkHold(taskId: string): Promise<unknown> {
  return fetchJson(`${taskPath(taskId)}/send-back`, { init: { method: "POST" } });
}
