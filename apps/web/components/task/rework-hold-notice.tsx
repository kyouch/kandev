"use client";

import { useEffect, useState } from "react";
import { useTranslation } from "react-i18next";
import { Button } from "@kandev/ui/button";
import {
  getReworkHold,
  sendBackReworkHold,
  type ReworkHold,
} from "@/lib/api/domains/rework-hold-api";
import type { TaskStatusSummaryReworkHold } from "@/lib/types/task-status-summary";

type ReworkHoldNoticeProps = {
  taskId: string | null;
  hold?: TaskStatusSummaryReworkHold | null;
};

/** Reads the findings of the refused return, which the task summary leaves out. */
function useReworkFindings(taskId: string, heldAt: string) {
  const [details, setDetails] = useState<ReworkHold | null>(null);
  useEffect(() => {
    let active = true;
    setDetails(null);
    getReworkHold(taskId).then(
      (next) => active && setDetails(next),
      () => undefined,
    );
    return () => {
      active = false;
    };
  }, [taskId, heldAt]);
  return details?.findings ?? "";
}

function ReworkHoldDetails({
  taskId,
  hold,
}: {
  taskId: string;
  hold: TaskStatusSummaryReworkHold;
}) {
  const { t } = useTranslation();
  const findings = useReworkFindings(taskId, hold.held_at);
  const [pending, setPending] = useState(false);
  const [failed, setFailed] = useState(false);

  const sendBack = async () => {
    setPending(true);
    setFailed(false);
    try {
      await sendBackReworkHold(taskId);
    } catch {
      setFailed(true);
    } finally {
      setPending(false);
    }
  };

  return (
    <section
      className="shrink-0 border-b border-amber-500/40 bg-amber-500/10 px-3 py-2"
      data-testid="task-rework-hold"
    >
      <div className="flex min-w-0 flex-col gap-2 sm:flex-row sm:items-center sm:gap-3">
        <p className="min-w-0 break-words text-sm sm:flex-1" role="status" aria-live="polite">
          <span className="font-medium">{t("task:reworkHoldTitle")}</span>{" "}
          {hold.target_step
            ? t("task:reworkHoldReason", { count: hold.rounds, step: hold.target_step })
            : t("task:reworkHoldReasonStepRemoved", { count: hold.rounds })}
        </p>
        {hold.target_step && (
          <Button
            type="button"
            variant="outline"
            className="h-auto min-h-7 max-w-full self-start whitespace-normal bg-background py-1 dark:bg-background dark:hover:bg-muted max-md:min-h-11 sm:self-auto [@media(pointer:coarse)]:min-h-11"
            disabled={pending}
            onClick={() => void sendBack()}
            data-testid="task-rework-hold-send-back"
          >
            {t("task:reworkHoldSendBack", { step: hold.target_step })}
          </Button>
        )}
      </div>
      {findings && (
        <div className="mt-2 text-xs">
          <p className="font-medium text-muted-foreground">{t("task:reworkHoldFindings")}</p>
          <p
            className="mt-1 max-h-32 overflow-y-auto whitespace-pre-wrap break-words"
            data-testid="task-rework-hold-findings"
            tabIndex={0}
          >
            {findings}
          </p>
        </div>
      )}
      {failed && (
        <p className="mt-2 text-xs text-destructive" role="alert">
          {t("task:reworkHoldSendBackFailed")}
        </p>
      )}
    </section>
  );
}

/** Says why the task waits for a person and offers the return that was refused. */
export function ReworkHoldNotice({ taskId, hold }: ReworkHoldNoticeProps) {
  if (!taskId || !hold) return null;
  return <ReworkHoldDetails taskId={taskId} hold={hold} />;
}
