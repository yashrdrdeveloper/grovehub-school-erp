import type React from "react";
import { useTheme } from "next-themes";
import { Button, BUTTON_VARIANT } from "../../../button";
import { CONTROL_SIZE } from "../../../constants/controlSize";
import { THEME_VS_CONFIG } from "../constants/theme.themeOptionsConfig";
import { getThemeOption } from "../helpers/theme.themeOption";
import type { ThemeToggleProps } from "./types/themeToggle.props";
import { THEME_TOGGLE_ICON_CLASSES } from "./styles/themeToggle.classes";

export const ThemeToggle: React.FC<ThemeToggleProps> = (props) => {
  const { label } = props;
  const { setTheme, theme } = useTheme();
  const themeConfig = THEME_VS_CONFIG[getThemeOption(theme)];
  const accessibleLabel = label ?? __("{{theme}}. Change theme", { theme: __(themeConfig.label) });
  const IconComponent = themeConfig.icon;

  return (
    <Button
      aria-label={accessibleLabel}
      iconOnly
      onClick={() => setTheme(themeConfig.nextOption)}
      size={CONTROL_SIZE.MD}
      type="button"
      variant={BUTTON_VARIANT.OUTLINE}
    >
      <IconComponent aria-hidden="true" className={THEME_TOGGLE_ICON_CLASSES} />
    </Button>
  );
};
