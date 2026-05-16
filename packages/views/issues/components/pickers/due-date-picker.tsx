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
import { useT } from "../../../i18n";

type DateField = "start_date" | "due_date";

function IssueDatePicker({
  value,
  field,
  onUpdate,
  trigger: customTrigger,
  triggerRender,
  align = "start",
  defaultOpen = false,
}: {
  value: string | null;
  field: DateField;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
  /** Open the popover on first mount. Used by progressive-disclosure
   *  sidebars so a newly-added field immediately enters edit state. */
  defaultOpen?: boolean;
}) {
  const { t } = useT("issues");
  const [open, setOpen] = useState(defaultOpen);
  const date = value ? new Date(value) : undefined;
  const isOverdue = field === "due_date" && date ? date < new Date() : false;
  const triggerLabel =
    field === "start_date"
      ? t(($) => $.pickers.start_date.trigger_label)
      : t(($) => $.pickers.due_date.trigger_label);
  const clearLabel =
    field === "start_date"
      ? t(($) => $.pickers.start_date.clear_action)
      : t(($) => $.pickers.due_date.clear_action);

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
              <span className="text-muted-foreground">{triggerLabel}</span>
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
  align,
  defaultOpen,
}: {
  startDate: string | null;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
  defaultOpen?: boolean;
}) {
  return (
    <IssueDatePicker
      value={startDate}
      field="start_date"
      onUpdate={onUpdate}
      trigger={trigger}
      triggerRender={triggerRender}
      align={align}
      defaultOpen={defaultOpen}
    />
  );
}

export function DueDatePicker({
  dueDate,
  onUpdate,
  trigger,
  triggerRender,
  align,
  defaultOpen,
}: {
  dueDate: string | null;
  onUpdate: (updates: Partial<UpdateIssueRequest>) => void;
  trigger?: React.ReactNode;
  triggerRender?: React.ReactElement;
  align?: "start" | "center" | "end";
  defaultOpen?: boolean;
}) {
  return (
    <IssueDatePicker
      value={dueDate}
      field="due_date"
      onUpdate={onUpdate}
      trigger={trigger}
      triggerRender={triggerRender}
      align={align}
      defaultOpen={defaultOpen}
    />
  );
}
