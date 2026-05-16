"use client";

import { useEffect, useMemo, useRef } from "react";
import { CalendarDays, CircleDashed, ListTodo } from "lucide-react";
import type { Issue } from "@multica/core/types";
import { PRIORITY_CONFIG, STATUS_CONFIG } from "@multica/core/issues/config";
import { useWorkspacePaths } from "@multica/core/paths";
import {
  GanttFeatureItem,
  GanttFeatureList,
  GanttFeatureListGroup,
  GanttHeader,
  GanttProvider,
  GanttSidebar,
  GanttSidebarGroup,
  GanttSidebarItem,
  GanttTimeline,
  GanttToday,
  type GanttFeature,
  type GanttStatus,
} from "@multica/ui/components/ui/gantt";
import { Badge } from "@multica/ui/components/ui/badge";
import { cn } from "@multica/ui/lib/utils";
import { AppLink } from "../../navigation";
import { StatusIcon } from "../../issues/components/status-icon";
import { PriorityIcon } from "../../issues/components/priority-icon";
import type { ChildProgress } from "../../issues/components/list-row";

const DAY_MS = 24 * 60 * 60 * 1000;
const PLANNED_DURATION_DAYS = 7;

type ScheduledIssue = {
  issue: Issue;
  startAt: Date;
  endAt: Date;
  overdue: boolean;
};

type GanttFeatureWithIssue = GanttFeature & {
  issue: Issue;
  overdue: boolean;
};

const STATUS_COLORS: Record<Issue["status"], string> = {
  backlog: "var(--primary)",
  todo: "var(--primary)",
  in_progress: "var(--warning)",
  in_review: "var(--success)",
  done: "var(--info)",
  blocked: "var(--destructive)",
  cancelled: "var(--muted-foreground)",
};

function startOfDay(date: Date) {
  const d = new Date(date);
  d.setHours(0, 0, 0, 0);
  return d;
}

function addDays(date: Date, days: number) {
  const d = new Date(date);
  d.setDate(d.getDate() + days);
  return d;
}

function parseDate(value: string | null) {
  if (!value) return null;
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? null : startOfDay(date);
}

function formatShortDate(date: Date) {
  return new Intl.DateTimeFormat(undefined, {
    month: "short",
    day: "numeric",
  }).format(date);
}

function daysBetween(start: Date, end: Date) {
  return Math.round((startOfDay(end).getTime() - startOfDay(start).getTime()) / DAY_MS);
}

function toGanttStatus(status: Issue["status"]): GanttStatus {
  return {
    id: status,
    name: STATUS_CONFIG[status].label,
    color: STATUS_COLORS[status],
  };
}

function progressPercent(issue: Issue, progress?: ChildProgress) {
  if (progress && progress.total > 0) {
    return Math.round((progress.done / progress.total) * 100);
  }
  return issue.status === "done" ? 100 : 0;
}

export function ProjectGanttView({
  issues,
  childProgressMap,
}: {
  issues: Issue[];
  childProgressMap: Map<string, ChildProgress>;
}) {
  const wsPaths = useWorkspacePaths();
  const today = useMemo(() => startOfDay(new Date()), []);
  const model = useMemo(() => buildGanttModel(issues, today), [issues, today]);

  const features = useMemo<GanttFeatureWithIssue[]>(
    () =>
      model.scheduled.map(({ issue, startAt, endAt, overdue }) => ({
        id: issue.id,
        name: `${issue.identifier || ""} ${issue.title}`.trim(),
        startAt,
        endAt,
        status: toGanttStatus(issue.status),
        lane: issue.status,
        issue,
        overdue,
      })),
    [model.scheduled],
  );
  const beforeTodayFeatures = useMemo(
    () =>
      features
        .filter((feature) => feature.startAt.getTime() <= today.getTime())
        .sort((a, b) => a.startAt.getTime() - b.startAt.getTime()),
    [features, today],
  );
  const todayFeatureId = useMemo(
    () =>
      beforeTodayFeatures.find(
        (feature) =>
          feature.startAt.getTime() <= today.getTime() &&
          feature.endAt.getTime() >= today.getTime(),
      )?.id,
    [beforeTodayFeatures, today],
  );

  if (issues.length === 0) {
    return (
      <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 text-muted-foreground">
        <ListTodo className="h-10 w-10 text-muted-foreground/40" />
        <p className="text-sm">No issues to schedule</p>
      </div>
    );
  }

  if (features.length === 0) {
    return (
      <div className="flex min-h-0 flex-1 flex-col items-center justify-center gap-3 text-muted-foreground">
        <CalendarDays className="h-10 w-10 text-muted-foreground/40" />
        <p className="text-sm">No scheduled issues</p>
        <p className="max-w-sm text-center text-xs">
          Add start or due dates to project issues to place them on the Gantt timeline.
        </p>
      </div>
    );
  }

  return (
    <div className="flex min-h-0 flex-1 flex-col bg-background">
      <div className="flex items-center justify-between border-b bg-background px-4 py-3 text-xs text-muted-foreground">
        <div className="flex min-w-0 items-center gap-2">
          <div className="flex h-7 w-7 items-center justify-center rounded-md border bg-muted/30">
            <CalendarDays className="h-3.5 w-3.5" />
          </div>
          <div className="min-w-0">
            <div className="font-medium text-foreground">Timeline</div>
            <div>
              {formatShortDate(model.startAt)} - {formatShortDate(model.endAt)}
            </div>
          </div>
        </div>
        <div className="flex items-center gap-2">
          <Badge variant="secondary" className="h-6 px-2 text-[11px]">
            {features.length} scheduled
          </Badge>
          <span>{model.unscheduled.length} unscheduled</span>
        </div>
      </div>

      <div className="h-[560px] min-h-[420px] overflow-hidden border-b">
        <GanttProvider className="rounded-none border-0 bg-background" range="daily" zoom={86}>
          <GanttSidebar className="w-[300px]">
            <GanttSidebarGroup name="Before today">
              {beforeTodayFeatures.length > 0 ? (
                beforeTodayFeatures.map((feature) => (
                  <SidebarLocatorItem
                    feature={feature}
                    isToday={feature.id === todayFeatureId}
                    key={feature.id}
                  />
                ))
              ) : (
                <div className="px-2.5 py-3 text-xs text-muted-foreground">
                  No issues before today
                </div>
              )}
            </GanttSidebarGroup>
          </GanttSidebar>
          <GanttTimeline>
            <GanttHeader />
            <GanttFeatureList>
              <GanttFeatureListGroup>
                {features.map((feature) => {
                  const progress = progressPercent(
                    feature.issue,
                    childProgressMap.get(feature.issue.id),
                  );
                  return (
                    <GanttFeatureItem key={feature.id} {...feature}>
                      <div className="flex min-w-0 flex-1 items-center gap-2">
                        <span
                          className="h-2 w-2 shrink-0 rounded-full"
                          style={{ backgroundColor: feature.status.color }}
                        />
                        <span className="truncate font-medium">{feature.issue.title}</span>
                      </div>
                      <div className="flex shrink-0 items-center gap-1 text-muted-foreground">
                        {progress > 0 ? <span>{progress}%</span> : null}
                        <span
                          className={cn(
                            "h-1.5 w-1.5 rounded-full",
                            feature.overdue && feature.issue.status !== "done"
                              ? "bg-destructive"
                              : "bg-transparent",
                          )}
                        />
                      </div>
                    </GanttFeatureItem>
                  );
                })}
              </GanttFeatureListGroup>
            </GanttFeatureList>
            <GanttToday />
          </GanttTimeline>
        </GanttProvider>
      </div>

      {model.unscheduled.length > 0 && (
        <div className="border-t bg-muted/15 px-4 py-4">
          <div className="mb-2 flex items-center gap-2 text-xs font-medium text-muted-foreground">
            <CircleDashed className="h-3.5 w-3.5" />
            Unscheduled
          </div>
          <div className="grid gap-2 md:grid-cols-2 xl:grid-cols-3">
            {model.unscheduled.map((issue) => (
              <AppLink
                key={issue.id}
                href={wsPaths.issueDetail(issue.identifier || issue.id)}
                className="rounded-md border bg-background px-3 py-2 text-sm shadow-sm transition-colors hover:bg-accent/40"
              >
                <div className="flex items-center gap-2">
                  <span className="shrink-0 text-xs text-muted-foreground">
                    {issue.identifier}
                  </span>
                  <span className="truncate font-medium">{issue.title}</span>
                </div>
                <div className="mt-2 flex items-center gap-2 text-xs text-muted-foreground">
                  <StatusIcon status={issue.status} />
                  <span>{STATUS_CONFIG[issue.status].label}</span>
                  <PriorityIcon priority={issue.priority} />
                  <span>{PRIORITY_CONFIG[issue.priority].label}</span>
                </div>
              </AppLink>
            ))}
          </div>
        </div>
      )}
    </div>
  );
}

function SidebarLocatorItem({
  feature,
  isToday,
}: {
  feature: GanttFeatureWithIssue;
  isToday: boolean;
}) {
  const ref = useRef<HTMLDivElement | null>(null);

  useEffect(() => {
    if (isToday) {
      ref.current?.scrollIntoView({ block: "center" });
    }
  }, [isToday]);

  return (
    <div ref={ref}>
      <GanttSidebarItem
        className={cn(isToday && "bg-accent text-accent-foreground")}
        feature={feature}
      />
    </div>
  );
}

function buildGanttModel(issues: Issue[], today: Date) {
  const scheduled = issues
    .map((issue) => {
      const explicitStart = parseDate(issue.start_date);
      const due = parseDate(issue.due_date);
      if (!explicitStart && !due) return null;

      const startAt = explicitStart ?? addDays(due!, -(PLANNED_DURATION_DAYS - 1));
      const rawEndAt = due ?? addDays(explicitStart!, PLANNED_DURATION_DAYS - 1);
      const endAt = rawEndAt < startAt ? startAt : rawEndAt;

      return {
        issue,
        startAt,
        endAt,
        overdue: endAt.getTime() < today.getTime() && issue.status !== "done",
      };
    })
    .filter((item): item is ScheduledIssue => !!item)
    .sort((a, b) => a.startAt.getTime() - b.startAt.getTime());

  const unscheduled = issues
    .filter((issue) => !parseDate(issue.start_date) && !parseDate(issue.due_date))
    .sort((a, b) => a.position - b.position);

  const startAt = scheduled.reduce(
    (min, item) => (item.startAt < min ? item.startAt : min),
    addDays(today, -7),
  );
  const endAt = scheduled.reduce(
    (max, item) => (item.endAt > max ? item.endAt : max),
    addDays(today, 14),
  );

  return {
    startAt,
    endAt,
    scheduled,
    unscheduled,
    totalDays: Math.max(daysBetween(startAt, endAt) + 1, 1),
  };
}
