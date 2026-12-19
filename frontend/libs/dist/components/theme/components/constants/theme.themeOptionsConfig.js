import { Monitor, Moon, Sun } from "lucide-react";
import { THEME_OPTION } from "./theme.themeOption";
export const THEME_VS_CONFIG = {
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
