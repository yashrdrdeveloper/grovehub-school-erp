import { Monitor, Moon, Sun } from "lucide-react";
import { THEME_OPTION } from "./theme.themeOption";
import type { ThemeOption } from "./types/theme.themeOption";
import type { ThemeOptionsConfig } from "./types/theme.themeOptionsConfig";

export const THEME_VS_CONFIG: Record<ThemeOption, ThemeOptionsConfig> = {
  [THEME_OPTION.DARK]: {
    icon: Moon,
    label: "Dark theme",
    nextOption: THEME_OPTION.SYSTEM,
  },
  [THEME_OPTION.LIGHT]: {
    icon: Sun,
    label: "Light theme",
    nextOption: THEME_OPTION.DARK,
  },
  [THEME_OPTION.SYSTEM]: {
    icon: Monitor,
    label: "System theme",
    nextOption: THEME_OPTION.LIGHT,
  },
};
