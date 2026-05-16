"use client";

import { useEffect } from "react";
import { useQueryClient } from "@tanstack/react-query";
import { api } from "../api";
import type { TaskMessagePayload } from "../types";
import { chatKeys } from "./queries";

interface UseTaskMessageStreamOptions {
  enabled?: boolean;
}

export function useTaskMessageStream(
  taskId: string | null | undefined,
  options?: UseTaskMessageStreamOptions,
) {
  const qc = useQueryClient();
  const enabled = options?.enabled ?? true;

  useEffect(() => {
    if (!enabled || !taskId || !isUUIDLike(taskId)) return;

    const queryKey = chatKeys.taskMessages(taskId);
    const existing = qc.getQueryData<TaskMessagePayload[]>(queryKey) ?? [];
    const since = existing.reduce((max, msg) => Math.max(max, msg.seq), -1);
    const controller = new AbortController();

    api
      .streamTaskMessages(taskId, {
        since,
        signal: controller.signal,
        onMessage: (message) => {
          qc.setQueryData<TaskMessagePayload[]>(queryKey, (current = []) => {
            const next = current.filter((item) => item.seq !== message.seq);
            next.push(message);
            next.sort((a, b) => a.seq - b.seq);
            return next;
          });
        },
      })
      .catch((err) => {
        if (controller.signal.aborted) return;
        console.warn("task message stream closed", err);
      });

    return () => {
      controller.abort();
    };
  }, [enabled, qc, taskId]);
}

function isUUIDLike(value: string) {
  return /^[0-9a-f]{8}-[0-9a-f]{4}-[1-5][0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i.test(
    value,
  );
}
