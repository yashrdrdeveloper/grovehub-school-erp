import { THEME_OPTION } from "../constants/theme.themeOption";
import type { ThemeOption } from "../constants/types/theme.themeOption";

export const getThemeOption = (theme: string | undefined): ThemeOption => {
  if (theme === THEME_OPTION.DARK || theme === THEME_OPTION.LIGHT) return theme;

  return THEME_OPTION.SYSTEM;
};
