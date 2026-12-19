import type { THEME_OPTION } from "../theme.themeOption";

export type ThemeOption = (typeof THEME_OPTION)[keyof typeof THEME_OPTION];
