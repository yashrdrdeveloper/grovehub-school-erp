import { Monitor, Moon, Sun } from "lucide-react";
import { useTheme } from "next-themes";
import { useLocalization } from "../../../hooks/useLocalization/useLocalization";
import type React from "react";
import { BUTTON_VARIANT } from "../button";
import { IconButton } from "../iconButton/IconButton";
import { CONTROL_SIZE } from "../types/controlSize";
import type { ThemeToggleProps } from "./types/themeToggle.props";
import { THEME_TOGGLE_ICON_CLASSES } from "./styles/themeToggle.classes";

type ThemeOption = "light" | "dark" | "system";
const NEXT_THEME: Record<ThemeOption, ThemeOption> = { light: "dark", dark: "system", system: "light" };
const THEME_LABELS: Record<ThemeOption, string> = { light: "Light theme", dark: "Dark theme", system: "System theme" };
const THEME_ICONS = { light: Sun, dark: Moon, system: Monitor } as const;

export const ThemeToggle = (props: ThemeToggleProps): React.JSX.Element => {
  const { label } = props;
  const { setTheme, theme } = useTheme();
  const { __ } = useLocalization();
  let currentTheme: ThemeOption = "system";
  if (theme === "dark") currentTheme = "dark";
  if (theme === "light") currentTheme = "light";
  const IconComponent = THEME_ICONS[currentTheme];
  let accessibleLabel = __("{{theme}}. Change theme", { theme: __(THEME_LABELS[currentTheme]) });
  if (label !== undefined) accessibleLabel = label;
  return <IconButton label={accessibleLabel} onClick={() => setTheme(NEXT_THEME[currentTheme])} size={CONTROL_SIZE.MD} variant={BUTTON_VARIANT.OUTLINE}><IconComponent aria-hidden="true" className={THEME_TOGGLE_ICON_CLASSES} /></IconButton>;
};
