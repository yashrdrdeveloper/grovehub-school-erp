import { jsx as _jsx } from "react/jsx-runtime";
import { useTheme } from "next-themes";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { THEME_VS_CONFIG } from "../constants/theme.themeOptionsConfig";
import { getThemeOption } from "../helpers/theme.themeOption";
import { THEME_TOGGLE_ICON_CLASSES } from "./styles/themeToggle.classes";
export const ThemeToggle = (props) => {
    const { label } = props;
    const { setTheme, theme } = useTheme();
    const themeConfig = THEME_VS_CONFIG[getThemeOption(theme)];
    const accessibleLabel = label ?? __("{{theme}}. Change theme", { theme: __(themeConfig.label) });
    const IconComponent = themeConfig.icon;
    return (_jsx(Button, { "aria-label": accessibleLabel, iconOnly: true, onClick: () => setTheme(themeConfig.nextOption), size: CONTROL_SIZE.MD, type: "button", variant: BUTTON_VARIANT.OUTLINE, children: _jsx(IconComponent, { "aria-hidden": "true", className: THEME_TOGGLE_ICON_CLASSES }) }));
};
