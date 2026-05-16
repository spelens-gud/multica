"use client";

import { useState } from "react";
import { CalendarDays } from "lucide-react";
import type { UpdateIssueRequest } from "@multica/core/types";
import { Calendar } from "@multica/ui/components/ui/calendar";
import {
  Popover,
  PopoverTrigger,
  PopoverContent,
} from "@multica/ui/components/ui/popover";
import { Button } from "@multica/ui/components/ui/button";

type DateField = "start_date" | "due_date";

function IssueDatePicker({
  value,
  field,
  label,
  clearLabel,
  onUpdate,
  trigger: customTrigger,
  triggerRender,
  align = "start",
}: {
  value: string | null;
  field: DateField;
  label: string;
  clearLabel: string;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
}) {
  const [open, setOpen] = useState(false);
  const date = value ? new Date(value) : undefined;
  const isOverdue = field === "due_date" && date ? date < new Date() : false;

  return (
    <Popover open={open} onOpenChange={setOpen}>
      <PopoverTrigger
        className={triggerRender ? undefined : "flex items-center gap-1.5 cursor-pointer rounded px-1 -mx-1 hover:bg-accent/30 transition-colors"}
        render={triggerRender}
      >
        {customTrigger ?? (
          <>
            <CalendarDays className="h-3.5 w-3.5 text-muted-foreground" />
            {date ? (
              <span className={isOverdue ? "text-destructive" : ""}>
                {date.toLocaleDateString("en-US", { month: "short", day: "numeric" })}
              </span>
            ) : (
              <span className="text-muted-foreground">{label}</span>
            )}
          </>
        )}
      </PopoverTrigger>
      <PopoverContent className="w-auto p-0" align={align}>
        <Calendar
          mode="single"
          selected={date}
          onSelect={(d: Date | undefined) => {
            onUpdate({ [field]: d ? d.toISOString() : null });
            setOpen(false);
          }}
        />
        {date && (
          <div className="border-t px-3 py-2">
            <Button
              variant="ghost"
              size="xs"
              onClick={() => {
                onUpdate({ [field]: null });
                setOpen(false);
              }}
              className="text-muted-foreground hover:text-foreground"
            >
              {clearLabel}
            </Button>
          </div>
        )}
      </PopoverContent>
    </Popover>
  );
}

export function StartDatePicker({
  startDate,
  onUpdate,
  trigger,
  triggerRender,
  align = "start",
}: {
  startDate: string | null;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
}) {
  return (
    <IssueDatePicker
      value={startDate}
      field="start_date"
      label="Start date"
      clearLabel="Clear start date"
      onUpdate={onUpdate}
      trigger={trigger}
      triggerRender={triggerRender}
      align={align}
    />
  );
}

export function DueDatePicker({
  dueDate,
  onUpdate,
  trigger,
  triggerRender,
  align = "start",
}: {
  dueDate: string | null;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
}) {
  return (
    <IssueDatePicker
      value={dueDate}
      field="due_date"
      label="Due date"
      clearLabel="Clear due date"
      onUpdate={onUpdate}
      trigger={trigger}
      triggerRender={triggerRender}
      align={align}
    />
  );
}
