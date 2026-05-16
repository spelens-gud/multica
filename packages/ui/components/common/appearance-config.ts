export type AppearanceMode = "light" | "dark" | "system";
export type ReduceMotionMode = "system" | "on" | "off";

export interface ChromeThemeConfig {
  accent: string;
  surface: string;
  ink: string;
  contrast: number;
  fonts: {
    ui: string;
    code: string;
  };
  opaqueWindows: boolean;
  semanticColors: {
    diffAdded: string;
    diffRemoved: string;
    skill: string;
  };
}

export interface AppearanceSettings {
  mode: AppearanceMode;
  lightThemeId: AppearanceThemeId;
  darkThemeId: AppearanceThemeId;
  lightChromeTheme: ChromeThemeConfig;
  darkChromeTheme: ChromeThemeConfig;
  usePointerCursors: boolean;
  reduceMotion: ReduceMotionMode;
  sansFontSize: number;
  codeFontSize: number;
  useFontSmoothing: boolean;
}

export interface AppearanceThemePreset {
  id: AppearanceThemeId;
  label: string;
  light: ChromeThemeConfig;
  dark: ChromeThemeConfig;
}

export type AppearanceThemeId =
  | "catppuccin"
  | "github"
  | "solarized"
  | "gruvbox"
  | "nord"
  | "dracula"
  | "tokyo-night"
  | "rose-pine";

export const APPEARANCE_STORAGE_KEY = "multica:appearance";
export const APPEARANCE_CHANGE_EVENT = "multica:appearance-change";

const uiFallback =
  '-apple-system, BlinkMacSystemFont, "Segoe UI", "PingFang SC", "Microsoft YaHei", "Noto Sans CJK SC", sans-serif';
const codeFallback = 'ui-monospace, SFMono-Regular, Menlo, Consolas, monospace';

function chromeTheme(
  config: Omit<ChromeThemeConfig, "fonts" | "semanticColors" | "opaqueWindows"> &
    Partial<Pick<ChromeThemeConfig, "fonts" | "semanticColors" | "opaqueWindows">>,
): ChromeThemeConfig {
  return {
    opaqueWindows: false,
    fonts: {
      ui: "LXGW WenKai",
      code: "Manle Mono NE CN",
    },
    semanticColors: {
      diffAdded: "#40a02b",
      diffRemoved: "#d20f39",
      skill: config.accent,
    },
    ...config,
  };
}

export const appearanceThemePresets: AppearanceThemePreset[] = [
  {
    id: "catppuccin",
    label: "Catppuccin",
    light: chromeTheme({
      surface: "#eff1f5",
      ink: "#4c4f69",
      accent: "#8839ef",
      contrast: 61,
      semanticColors: {
        diffAdded: "#40a02b",
        diffRemoved: "#d20f39",
        skill: "#8839ef",
      },
    }),
    dark: chromeTheme({
      surface: "#1e1e2e",
      ink: "#cdd6f4",
      accent: "#cba6f7",
      contrast: 66,
      semanticColors: {
        diffAdded: "#a6e3a1",
        diffRemoved: "#f38ba8",
        skill: "#cba6f7",
      },
    }),
  },
  {
    id: "github",
    label: "GitHub",
    light: chromeTheme({
      surface: "#ffffff",
      ink: "#1f2328",
      accent: "#0969da",
      contrast: 56,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#1a7f37",
        diffRemoved: "#cf222e",
        skill: "#8250df",
      },
    }),
    dark: chromeTheme({
      surface: "#0d1117",
      ink: "#e6edf3",
      accent: "#2f81f7",
      contrast: 64,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#3fb950",
        diffRemoved: "#f85149",
        skill: "#a371f7",
      },
    }),
  },
  {
    id: "solarized",
    label: "Solarized",
    light: chromeTheme({
      surface: "#fdf6e3",
      ink: "#586e75",
      accent: "#268bd2",
      contrast: 54,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#859900",
        diffRemoved: "#dc322f",
        skill: "#6c71c4",
      },
    }),
    dark: chromeTheme({
      surface: "#002b36",
      ink: "#93a1a1",
      accent: "#268bd2",
      contrast: 62,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#859900",
        diffRemoved: "#dc322f",
        skill: "#6c71c4",
      },
    }),
  },
  {
    id: "gruvbox",
    label: "Gruvbox",
    light: chromeTheme({
      surface: "#fbf1c7",
      ink: "#3c3836",
      accent: "#b57614",
      contrast: 58,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#79740e",
        diffRemoved: "#9d0006",
        skill: "#8f3f71",
      },
    }),
    dark: chromeTheme({
      surface: "#282828",
      ink: "#ebdbb2",
      accent: "#fabd2f",
      contrast: 64,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#b8bb26",
        diffRemoved: "#fb4934",
        skill: "#d3869b",
      },
    }),
  },
  {
    id: "nord",
    label: "Nord",
    light: chromeTheme({
      surface: "#eceff4",
      ink: "#2e3440",
      accent: "#5e81ac",
      contrast: 55,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#a3be8c",
        diffRemoved: "#bf616a",
        skill: "#b48ead",
      },
    }),
    dark: chromeTheme({
      surface: "#2e3440",
      ink: "#eceff4",
      accent: "#88c0d0",
      contrast: 63,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#a3be8c",
        diffRemoved: "#bf616a",
        skill: "#b48ead",
      },
    }),
  },
  {
    id: "dracula",
    label: "Dracula",
    light: chromeTheme({
      surface: "#f8f8f2",
      ink: "#282a36",
      accent: "#bd93f9",
      contrast: 57,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#50fa7b",
        diffRemoved: "#ff5555",
        skill: "#bd93f9",
      },
    }),
    dark: chromeTheme({
      surface: "#282a36",
      ink: "#f8f8f2",
      accent: "#bd93f9",
      contrast: 66,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#50fa7b",
        diffRemoved: "#ff5555",
        skill: "#bd93f9",
      },
    }),
  },
  {
    id: "tokyo-night",
    label: "Tokyo Night",
    light: chromeTheme({
      surface: "#d5d6db",
      ink: "#343b58",
      accent: "#34548a",
      contrast: 57,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#485e30",
        diffRemoved: "#8c4351",
        skill: "#5a4a78",
      },
    }),
    dark: chromeTheme({
      surface: "#1a1b26",
      ink: "#c0caf5",
      accent: "#7aa2f7",
      contrast: 65,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#9ece6a",
        diffRemoved: "#f7768e",
        skill: "#bb9af7",
      },
    }),
  },
  {
    id: "rose-pine",
    label: "Rose Pine",
    light: chromeTheme({
      surface: "#faf4ed",
      ink: "#575279",
      accent: "#907aa9",
      contrast: 56,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#56949f",
        diffRemoved: "#b4637a",
        skill: "#907aa9",
      },
    }),
    dark: chromeTheme({
      surface: "#191724",
      ink: "#e0def4",
      accent: "#c4a7e7",
      contrast: 64,
      fonts: { ui: "Inter", code: "Geist Mono" },
      semanticColors: {
        diffAdded: "#9ccfd8",
        diffRemoved: "#eb6f92",
        skill: "#c4a7e7",
      },
    }),
  },
];

export const defaultAppearanceSettings: AppearanceSettings = {
  mode: "system",
  lightThemeId: "catppuccin",
  darkThemeId: "catppuccin",
  lightChromeTheme: appearanceThemePresets[0]!.light,
  darkChromeTheme: appearanceThemePresets[0]!.dark,
  usePointerCursors: true,
  reduceMotion: "system",
  sansFontSize: 14,
  codeFontSize: 13,
  useFontSmoothing: true,
};

export function getAppearancePreset(id: AppearanceThemeId) {
  return appearanceThemePresets.find((preset) => preset.id === id) ?? appearanceThemePresets[0]!;
}

export function mergeAppearanceSettings(value: Partial<AppearanceSettings> | null | undefined): AppearanceSettings {
  return {
    ...defaultAppearanceSettings,
    ...value,
    lightChromeTheme: {
      ...defaultAppearanceSettings.lightChromeTheme,
      ...value?.lightChromeTheme,
      fonts: {
        ...defaultAppearanceSettings.lightChromeTheme.fonts,
        ...value?.lightChromeTheme?.fonts,
      },
      semanticColors: {
        ...defaultAppearanceSettings.lightChromeTheme.semanticColors,
        ...value?.lightChromeTheme?.semanticColors,
      },
    },
    darkChromeTheme: {
      ...defaultAppearanceSettings.darkChromeTheme,
      ...value?.darkChromeTheme,
      fonts: {
        ...defaultAppearanceSettings.darkChromeTheme.fonts,
        ...value?.darkChromeTheme?.fonts,
      },
      semanticColors: {
        ...defaultAppearanceSettings.darkChromeTheme.semanticColors,
        ...value?.darkChromeTheme?.semanticColors,
      },
    },
  };
}

export function readAppearanceSettings(): AppearanceSettings {
  if (typeof window === "undefined") return defaultAppearanceSettings;

  try {
    const raw = window.localStorage.getItem(APPEARANCE_STORAGE_KEY);
    return mergeAppearanceSettings(raw ? JSON.parse(raw) : null);
  } catch {
    return defaultAppearanceSettings;
  }
}

export function writeAppearanceSettings(settings: AppearanceSettings) {
  window.localStorage.setItem(APPEARANCE_STORAGE_KEY, JSON.stringify(settings));
  window.dispatchEvent(new CustomEvent(APPEARANCE_CHANGE_EVENT, { detail: settings }));
}

function cssFontStack(name: string, fallback: string) {
  const trimmed = name.trim();
  return trimmed ? `"${trimmed}", ${fallback}` : fallback;
}

function mix(from: string, amount: number, to: string) {
  return `color-mix(in oklab, ${from} ${amount}%, ${to})`;
}

function applyCssVar(root: HTMLElement, name: string, value: string | number) {
  root.style.setProperty(name, String(value));
}

export function applyAppearanceSettings(settings: AppearanceSettings, scheme: "light" | "dark") {
  const root = document.documentElement;
  const theme = scheme === "dark" ? settings.darkChromeTheme : settings.lightChromeTheme;
  const contrast = Math.max(30, Math.min(80, theme.contrast));
  const light = scheme === "light";
  const contrastBorder = Math.round(contrast * 0.32);
  const contrastMuted = Math.round(contrast * 0.16);
  const surfaceLift = light ? "white" : "black";
  const surfaceSink = light ? "black" : "white";

  applyCssVar(root, "--background", theme.surface);
  applyCssVar(root, "--foreground", theme.ink);
  applyCssVar(root, "--card", mix(theme.surface, theme.opaqueWindows ? 100 : 88, surfaceLift));
  applyCssVar(root, "--card-foreground", theme.ink);
  applyCssVar(root, "--popover", mix(theme.surface, theme.opaqueWindows ? 100 : 90, surfaceLift));
  applyCssVar(root, "--popover-foreground", theme.ink);
  applyCssVar(root, "--primary", theme.accent);
  applyCssVar(root, "--primary-foreground", theme.surface);
  applyCssVar(root, "--secondary", mix(theme.surface, 100 - contrastMuted, theme.ink));
  applyCssVar(root, "--secondary-foreground", theme.ink);
  applyCssVar(root, "--muted", mix(theme.surface, 100 - contrastMuted, theme.ink));
  applyCssVar(root, "--muted-foreground", mix(theme.ink, light ? 74 : 78, theme.surface));
  applyCssVar(root, "--accent", mix(theme.surface, 88, theme.accent));
  applyCssVar(root, "--accent-foreground", theme.ink);
  applyCssVar(root, "--destructive", theme.semanticColors.diffRemoved);
  applyCssVar(root, "--border", mix(theme.surface, 100 - contrastBorder, surfaceSink));
  applyCssVar(root, "--input", mix(theme.surface, 100 - Math.round(contrast * 0.26), surfaceSink));
  applyCssVar(root, "--ring", theme.accent);
  applyCssVar(root, "--chart-1", theme.accent);
  applyCssVar(root, "--chart-2", theme.semanticColors.skill);
  applyCssVar(root, "--chart-3", theme.semanticColors.diffAdded);
  applyCssVar(root, "--chart-4", light ? "#df8e1d" : "#f9e2af");
  applyCssVar(root, "--chart-5", light ? "#fe640b" : "#fab387");
  applyCssVar(root, "--sidebar", mix(theme.surface, theme.opaqueWindows ? 100 : 92, surfaceLift));
  applyCssVar(root, "--sidebar-foreground", theme.ink);
  applyCssVar(root, "--sidebar-primary", theme.accent);
  applyCssVar(root, "--sidebar-primary-foreground", theme.surface);
  applyCssVar(root, "--sidebar-accent", mix(theme.surface, 88, theme.accent));
  applyCssVar(root, "--sidebar-accent-foreground", theme.ink);
  applyCssVar(root, "--sidebar-border", mix(theme.surface, 100 - contrastBorder, surfaceSink));
  applyCssVar(root, "--sidebar-ring", theme.accent);
  applyCssVar(root, "--brand", theme.accent);
  applyCssVar(root, "--brand-foreground", theme.surface);
  applyCssVar(root, "--success", theme.semanticColors.diffAdded);
  applyCssVar(root, "--warning", light ? "#df8e1d" : "#f9e2af");
  applyCssVar(root, "--info", light ? "#209fb5" : "#89dceb");
  applyCssVar(root, "--priority", light ? "#fe640b" : "#fab387");
  applyCssVar(root, "--scrollbar-thumb", light ? "rgb(76 79 105 / 14%)" : "rgb(205 214 244 / 12%)");
  applyCssVar(root, "--scrollbar-thumb-hover", light ? "rgb(76 79 105 / 24%)" : "rgb(205 214 244 / 22%)");
  applyCssVar(root, "--scrollbar-track", "transparent");
  applyCssVar(root, "--font-sans", cssFontStack(theme.fonts.ui, uiFallback));
  applyCssVar(root, "--font-mono", cssFontStack(theme.fonts.code, codeFallback));
  applyCssVar(root, "--appearance-ui-font-size", `${settings.sansFontSize}px`);
  applyCssVar(root, "--appearance-code-font-size", `${settings.codeFontSize}px`);

  root.dataset.pointerCursors = settings.usePointerCursors ? "true" : "false";
  root.dataset.reduceMotion = settings.reduceMotion;
  root.dataset.fontSmoothing = settings.useFontSmoothing ? "true" : "false";
  root.dataset.translucentSidebar = theme.opaqueWindows ? "false" : "true";
}
