import { THEME_OPTION } from "../constants/theme.themeOption";
export const getThemeOption = (theme) => {
    if (theme === THEME_OPTION.DARK || theme === THEME_OPTION.LIGHT)
        return theme;
    return THEME_OPTION.SYSTEM;
};
