import { useEffect } from "react";
import { ThemeProvider as NextThemesProvider, useTheme } from "next-themes";
import {
  APPEARANCE_CHANGE_EVENT,
  APPEARANCE_STORAGE_KEY,
  applyAppearanceSettings,
  readAppearanceSettings,
  type AppearanceSettings,
} from "./appearance-config";

export { useTheme };
import { TooltipProvider } from "../ui/tooltip";

export const MULTICA_THEMES = [
  "light",
  "dark",
  "catppuccin-light",
  "catppuccin-dark",
] as const;

export type MulticaTheme = (typeof MULTICA_THEMES)[number] | "system";

function ThemeClassSync() {
  const { theme, resolvedTheme } = useTheme();
  const activeTheme = theme === "system" ? resolvedTheme : theme;

  useEffect(() => {
    if (!activeTheme) return;

    const root = document.documentElement;
    const isDark = activeTheme === "dark" || activeTheme === "catppuccin-dark";

    root.classList.toggle("dark", isDark);
    root.style.colorScheme = isDark ? "dark" : "light";
  }, [activeTheme]);

  return null;
}

function AppearanceSync() {
  const { theme, resolvedTheme } = useTheme();
  const activeTheme = theme === "system" ? resolvedTheme : theme;

  useEffect(() => {
    if (!activeTheme) return;

    const apply = (settings: AppearanceSettings) => {
      const scheme = activeTheme === "dark" || activeTheme === "catppuccin-dark" ? "dark" : "light";
      applyAppearanceSettings(settings, scheme);
    };

    apply(readAppearanceSettings());

    const handleChange = (event: Event) => {
      const detail = event instanceof CustomEvent ? event.detail : null;
      apply(detail ?? readAppearanceSettings());
    };
    const handleStorage = (event: StorageEvent) => {
      if (event.key === APPEARANCE_STORAGE_KEY) apply(readAppearanceSettings());
    };

    window.addEventListener(APPEARANCE_CHANGE_EVENT, handleChange);
    window.addEventListener("storage", handleStorage);
    return () => {
      window.removeEventListener(APPEARANCE_CHANGE_EVENT, handleChange);
      window.removeEventListener("storage", handleStorage);
    };
  }, [activeTheme]);

  return null;
}

export function ThemeProvider({
  children,
  ...props
}: React.ComponentProps<typeof NextThemesProvider>) {
  return (
    <NextThemesProvider
      attribute="class"
      defaultTheme="system"
      themes={[...MULTICA_THEMES]}
      enableSystem
      disableTransitionOnChange
      {...props}
    >
      <ThemeClassSync />
      <AppearanceSync />
      <TooltipProvider delay={500}>
        {children}
      </TooltipProvider>
    </NextThemesProvider>
  );
}
