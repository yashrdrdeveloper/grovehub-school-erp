import type React from "react";
export interface ThemeProviderProps {
    children: React.ReactNode;
    defaultTheme?: "system" | "light" | "dark";
    forcedTheme?: "light" | "dark";
    storageKey?: string;
}
export type ThemeProps = ThemeProviderProps;
