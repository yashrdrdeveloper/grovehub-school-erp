import type React from "react";
import { ThemeProvider } from "../../providers/themeProvider";
import { ThemeToggle } from "./components/themeToggle";
import type { ThemeToggleProps } from "./components/themeToggle/types/themeToggle.props";
import type { ThemeProps } from "../../providers/themeProvider/types/themeProvider.props";

const ThemeRoot: React.FC<ThemeProps> = (props) => <ThemeProvider {...props} />;

export const Theme: React.FC<ThemeProps> & {
  Toggle: React.FC<ThemeToggleProps>;
} = Object.assign(ThemeRoot, { Toggle: ThemeToggle });
