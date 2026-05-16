"use client";

import { useEffect, useMemo, useState } from "react";
import {
  Laptop,
  Moon,
  RotateCcw,
  Sun,
  type LucideIcon,
} from "lucide-react";
import {
  type AppearanceMode,
  type AppearanceSettings,
  type AppearanceThemeId,
  defaultAppearanceSettings,
  getAppearancePreset,
  appearanceThemePresets,
  readAppearanceSettings,
  writeAppearanceSettings,
} from "@multica/ui/components/common/appearance-config";
import { useTheme } from "@multica/ui/components/common/theme-provider";
import { Button } from "@multica/ui/components/ui/button";
import {
  Field,
  FieldContent,
  FieldDescription,
  FieldLabel,
  FieldTitle,
} from "@multica/ui/components/ui/field";
import { Input } from "@multica/ui/components/ui/input";
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@multica/ui/components/ui/select";
import { Slider } from "@multica/ui/components/ui/slider";
import { Switch } from "@multica/ui/components/ui/switch";
import { ToggleGroup, ToggleGroupItem } from "@multica/ui/components/ui/toggle-group";

type Scheme = "light" | "dark";

const modeOptions: {
  value: AppearanceMode;
  label: string;
  icon: LucideIcon;
}[] = [
  { value: "light", label: "Light", icon: Sun },
  { value: "dark", label: "Dark", icon: Moon },
  { value: "system", label: "System", icon: Laptop },
];

function currentScheme(mode: AppearanceMode, resolvedTheme: string | undefined): Scheme {
  if (mode === "system") return resolvedTheme === "dark" ? "dark" : "light";
  return mode;
}

function activeTheme(settings: AppearanceSettings, scheme: Scheme) {
  return scheme === "dark" ? settings.darkChromeTheme : settings.lightChromeTheme;
}

function updateActiveTheme(
  settings: AppearanceSettings,
  scheme: Scheme,
  updater: (theme: AppearanceSettings["lightChromeTheme"]) => AppearanceSettings["lightChromeTheme"],
): AppearanceSettings {
  return scheme === "dark"
    ? { ...settings, darkChromeTheme: updater(settings.darkChromeTheme) }
    : { ...settings, lightChromeTheme: updater(settings.lightChromeTheme) };
}

function CodePreview({ settings, scheme }: { settings: AppearanceSettings; scheme: Scheme }) {
  const theme = activeTheme(settings, scheme);
  const removed = scheme === "light" ? "#f2c6cc" : "#4d2b36";
  const added = scheme === "light" ? "#d6ead3" : "#2d4634";

  return (
    <div
      className="overflow-hidden rounded-lg border border-border"
      style={{ backgroundColor: theme.surface, color: theme.ink }}
    >
      <div className="grid grid-cols-2 text-xs">
        <div className="min-w-0 border-r border-border">
          <div className="flex h-8 items-center gap-3 px-4 font-mono">
            <span className="text-muted-foreground">1</span>
            <span>
              <span style={{ color: theme.accent }}>const</span>{" "}
              themePreview:{" "}
              <span style={{ color: scheme === "light" ? "#df8e1d" : "#fab387" }}>
                ThemeConfig
              </span>{" "}
              =
            </span>
          </div>
          <div className="flex h-8 items-center gap-3 px-4 font-mono" style={{ backgroundColor: removed }}>
            <span style={{ color: theme.semanticColors.diffRemoved }}>2</span>
            <span>
              surface: <span style={{ color: theme.semanticColors.diffAdded }}>"sidebar"</span>,
            </span>
          </div>
          <div className="flex h-8 items-center gap-3 px-4 font-mono" style={{ backgroundColor: removed }}>
            <span style={{ color: theme.semanticColors.diffRemoved }}>3</span>
            <span>
              accent: <span style={{ color: theme.semanticColors.diffAdded }}>"{theme.accent}"</span>,
            </span>
          </div>
        </div>
        <div className="min-w-0">
          <div className="flex h-8 items-center gap-3 px-4 font-mono">
            <span className="text-muted-foreground">1</span>
            <span>
              <span style={{ color: theme.accent }}>const</span>{" "}
              themePreview:{" "}
              <span style={{ color: scheme === "light" ? "#df8e1d" : "#fab387" }}>
                ThemeConfig
              </span>{" "}
              =
            </span>
          </div>
          <div className="flex h-8 items-center gap-3 px-4 font-mono" style={{ backgroundColor: added }}>
            <span style={{ color: theme.semanticColors.diffAdded }}>2</span>
            <span>
              surface: <span style={{ color: theme.semanticColors.diffAdded }}>"sidebar-elevated"</span>,
            </span>
          </div>
          <div className="flex h-8 items-center gap-3 px-4 font-mono" style={{ backgroundColor: added }}>
            <span style={{ color: theme.semanticColors.diffAdded }}>3</span>
            <span>
              contrast: <span style={{ color: theme.semanticColors.diffRemoved }}>{theme.contrast}</span>,
            </span>
          </div>
        </div>
      </div>
    </div>
  );
}

function ColorField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <Field orientation="horizontal" className="border-t border-border px-4 py-3">
      <FieldTitle>{label}</FieldTitle>
      <label className="flex h-8 items-center gap-2 rounded-lg border border-input bg-background px-2">
        <input
          aria-label={label}
          type="color"
          value={value}
          onChange={(event) => onChange(event.target.value)}
          className="size-4 rounded-full border-0 bg-transparent p-0"
        />
        <span className="min-w-0 flex-1 font-mono text-xs text-muted-foreground">{value.toUpperCase()}</span>
      </label>
    </Field>
  );
}

function TextField({
  label,
  value,
  onChange,
}: {
  label: string;
  value: string;
  onChange: (value: string) => void;
}) {
  return (
    <Field orientation="horizontal" className="border-t border-border px-4 py-3">
      <FieldTitle>{label}</FieldTitle>
      <Input value={value} onChange={(event) => onChange(event.target.value)} className="h-8" />
    </Field>
  );
}

function SettingRow({
  title,
  description,
  children,
}: {
  title: string;
  description?: string;
  children: React.ReactNode;
}) {
  return (
    <Field orientation="horizontal" className="border-t border-border px-4 py-3">
      <FieldContent>
        <FieldLabel>{title}</FieldLabel>
        {description ? <FieldDescription className="text-xs">{description}</FieldDescription> : null}
      </FieldContent>
      {children}
    </Field>
  );
}

export function AppearanceTab() {
  const { resolvedTheme, setTheme } = useTheme();
  const [settings, setSettings] = useState<AppearanceSettings>(() => readAppearanceSettings());
  const scheme = currentScheme(settings.mode, resolvedTheme);
  const theme = activeTheme(settings, scheme);
  const activeThemeId = scheme === "dark" ? settings.darkThemeId : settings.lightThemeId;

  const presetOptions = useMemo(() => appearanceThemePresets, []);

  useEffect(() => {
    setTheme(settings.mode);
    writeAppearanceSettings(settings);
  }, [settings, setTheme]);

  const commit = (next: AppearanceSettings) => {
    setSettings(next);
  };

  const setMode = (mode: AppearanceMode) => {
    commit({ ...settings, mode });
  };

  const setPreset = (id: AppearanceThemeId) => {
    const preset = getAppearancePreset(id);
    commit(
      scheme === "dark"
        ? { ...settings, darkThemeId: id, darkChromeTheme: preset.dark }
        : { ...settings, lightThemeId: id, lightChromeTheme: preset.light },
    );
  };

  const updateTheme = (updater: (theme: typeof settings.lightChromeTheme) => typeof settings.lightChromeTheme) => {
    commit(updateActiveTheme(settings, scheme, updater));
  };

  return (
    <div className="max-w-3xl space-y-4">
      <section className="overflow-hidden rounded-xl border border-border bg-card">
        <div className="flex items-start justify-between gap-4 px-4 py-4">
          <div>
            <h2 className="text-sm font-semibold">Theme</h2>
            <p className="mt-1 text-sm text-muted-foreground">Use light, dark, or match system settings.</p>
          </div>
          <ToggleGroup
            value={[settings.mode]}
            onValueChange={(next) => {
              if (next[0]) setMode(next[0] as AppearanceMode);
            }}
            variant="outline"
            size="sm"
            spacing={2}
          >
            {modeOptions.map((option) => {
              const Icon = option.icon;
              return (
                <ToggleGroupItem
                  key={option.value}
                  value={option.value}
                  className="gap-1.5 px-3"
                >
                  <Icon className="size-4" />
                  {option.label}
                </ToggleGroupItem>
              );
            })}
          </ToggleGroup>
        </div>
        <div className="px-4 pb-4">
          <CodePreview settings={settings} scheme={scheme} />
        </div>
      </section>

      <section className="overflow-hidden rounded-xl border border-border bg-card">
        <div className="grid grid-cols-[1fr_auto_auto] items-center gap-3 px-4 py-3">
          <div>
            <h2 className="text-sm font-semibold">{scheme === "dark" ? "Dark Theme" : "Light Theme"}</h2>
            <p className="mt-0.5 text-xs text-muted-foreground">Codex-style chrome and code appearance.</p>
          </div>
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              void navigator.clipboard.writeText(JSON.stringify(theme, null, 2));
            }}
          >
            Copy Theme
          </Button>
          <Select
            value={activeThemeId}
            onValueChange={(value) => setPreset(value as AppearanceThemeId)}
          >
            <SelectTrigger className="w-48">
              <SelectValue placeholder="Select theme" />
            </SelectTrigger>
            <SelectContent align="end" alignItemWithTrigger>
              <SelectGroup>
                {presetOptions.map((preset) => (
                  <SelectItem key={preset.id} value={preset.id}>
                    {preset.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            </SelectContent>
          </Select>
        </div>

        <ColorField label="Accent" value={theme.accent} onChange={(accent) => updateTheme((t) => ({ ...t, accent }))} />
        <ColorField label="Background" value={theme.surface} onChange={(surface) => updateTheme((t) => ({ ...t, surface }))} />
        <ColorField label="Foreground" value={theme.ink} onChange={(ink) => updateTheme((t) => ({ ...t, ink }))} />
        <TextField
          label="UI Font"
          value={theme.fonts.ui}
          onChange={(ui) => updateTheme((t) => ({ ...t, fonts: { ...t.fonts, ui } }))}
        />
        <TextField
          label="Code Font"
          value={theme.fonts.code}
          onChange={(code) => updateTheme((t) => ({ ...t, fonts: { ...t.fonts, code } }))}
        />
        <SettingRow title="Translucent sidebar">
          <Switch checked={!theme.opaqueWindows} onCheckedChange={(checked) => updateTheme((t) => ({ ...t, opaqueWindows: !checked }))} />
        </SettingRow>
        <SettingRow title="Contrast">
          <div className="flex w-56 items-center gap-3">
            <Slider
              value={[theme.contrast]}
              min={30}
              max={80}
              step={1}
              onValueChange={(value) => {
                const next = Array.isArray(value) ? value[0] : value;
                updateTheme((t) => ({ ...t, contrast: next ?? t.contrast }));
              }}
            />
            <span className="w-8 text-right text-sm tabular-nums text-muted-foreground">{theme.contrast}</span>
          </div>
        </SettingRow>
      </section>

      <section className="overflow-hidden rounded-xl border border-border bg-card">
        <SettingRow title="Use pointer cursor" description="Show a pointer cursor when hovering interactive elements.">
          <Switch checked={settings.usePointerCursors} onCheckedChange={(usePointerCursors) => commit({ ...settings, usePointerCursors })} />
        </SettingRow>
        <SettingRow title="Reduce motion" description="Reduce animations or match system preference.">
          <ToggleGroup
            value={[settings.reduceMotion]}
            onValueChange={(next) => {
              if (next[0]) commit({ ...settings, reduceMotion: next[0] as AppearanceSettings["reduceMotion"] });
            }}
            variant="outline"
            size="sm"
            spacing={2}
          >
            {(["system", "on", "off"] as const).map((value) => (
              <ToggleGroupItem
                key={value}
                value={value}
                className="px-3 capitalize"
              >
                {value}
              </ToggleGroupItem>
            ))}
          </ToggleGroup>
        </SettingRow>
        <SettingRow title="UI font size" description="Adjust the base UI font size used by Multica.">
          <div className="flex items-center gap-2">
            <Input
              type="number"
              min={11}
              max={18}
              value={settings.sansFontSize}
              onChange={(event) => commit({ ...settings, sansFontSize: Number(event.target.value) || 14 })}
              className="w-20 text-right"
            />
            <span className="text-sm text-muted-foreground">px</span>
          </div>
        </SettingRow>
        <SettingRow title="Code font size" description="Adjust the base code font size used by Multica.">
          <div className="flex items-center gap-2">
            <Input
              type="number"
              min={10}
              max={18}
              value={settings.codeFontSize}
              onChange={(event) => commit({ ...settings, codeFontSize: Number(event.target.value) || 13 })}
              className="w-20 text-right"
            />
            <span className="text-sm text-muted-foreground">px</span>
          </div>
        </SettingRow>
        <SettingRow title="Font smoothing" description="Use macOS-style antialiasing for text.">
          <Switch checked={settings.useFontSmoothing} onCheckedChange={(useFontSmoothing) => commit({ ...settings, useFontSmoothing })} />
        </SettingRow>
        <div className="border-t border-border px-4 py-3">
          <Button
            variant="outline"
            size="sm"
            onClick={() => commit(defaultAppearanceSettings)}
          >
            <RotateCcw className="size-4" />
            Reset Appearance
          </Button>
        </div>
      </section>
    </div>
  );
}
