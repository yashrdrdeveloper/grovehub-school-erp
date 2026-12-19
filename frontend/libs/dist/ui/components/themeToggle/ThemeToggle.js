import { jsx as _jsx } from "react/jsx-runtime";
import { Monitor, Moon, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { useLocalization } from "../../../hooks/useLocalization/useLocalization";
import { BUTTON_VARIANT } from "../button";
import { IconButton } from "../iconButton/IconButton";
import { CONTROL_SIZE } from "../types/controlSize";
import { THEME_TOGGLE_ICON_CLASSES } from "./styles/themeToggle.classes";
const NEXT_THEME = { light: "dark", dark: "system", system: "light" };
const THEME_LABELS = { light: "Light theme", dark: "Dark theme", system: "System theme" };
const THEME_ICONS = { light: Sun, dark: Moon, system: Monitor };
export const ThemeToggle = (props) => {
    const { label } = props;
    const { setTheme, theme } = useTheme();
    const { __ } = useLocalization();
    let currentTheme = "system";
    if (theme === "dark")
        currentTheme = "dark";
    if (theme === "light")
        currentTheme = "light";
    const IconComponent = THEME_ICONS[currentTheme];
    let accessibleLabel = __("{{theme}}. Change theme", { theme: __(THEME_LABELS[currentTheme]) });
    if (label !== undefined)
        accessibleLabel = label;
    return _jsx(IconButton, { label: accessibleLabel, onClick: () => setTheme(NEXT_THEME[currentTheme]), size: CONTROL_SIZE.MD, variant: BUTTON_VARIANT.OUTLINE, children: _jsx(IconComponent, { "aria-hidden": "true", className: THEME_TOGGLE_ICON_CLASSES }) });
};
