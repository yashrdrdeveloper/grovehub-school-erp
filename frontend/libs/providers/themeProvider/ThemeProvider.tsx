import type React from "react";
import { ThemeProvider as NextThemesProvider } from "next-themes";
import type { ThemeProviderProps } from "./types/themeProvider.props";

export const ThemeProvider: React.FC<ThemeProviderProps> = (props) => {
  const { children, defaultTheme = "system", forcedTheme, storageKey = "groovehub-theme" } = props;

  return (
    <NextThemesProvider
      attribute="class"
      defaultTheme={defaultTheme}
      enableSystem
      forcedTheme={forcedTheme}
      storageKey={storageKey}
    >
      {children}
    </NextThemesProvider>
  );
};
