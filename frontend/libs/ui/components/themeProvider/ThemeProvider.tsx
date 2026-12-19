import { ThemeProvider as NextThemesProvider } from "next-themes";
import type React from "react";
import type { ThemeProviderProps } from "./types/themeProvider.props";

export const ThemeProvider = (props: ThemeProviderProps): React.JSX.Element => {
  const { children, defaultTheme = "system", forcedTheme, storageKey = "groovehub-theme" } = props;
  return <NextThemesProvider attribute="class" defaultTheme={defaultTheme} enableSystem forcedTheme={forcedTheme} storageKey={storageKey}>{children}</NextThemesProvider>;
};
