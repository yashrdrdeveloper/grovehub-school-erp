import { jsx as _jsx } from "react/jsx-runtime";
import { ThemeProvider as NextThemesProvider } from "next-themes";
export const ThemeProvider = (props) => {
    const { children, defaultTheme = "system", forcedTheme, storageKey = "groovehub-theme" } = props;
    return (_jsx(NextThemesProvider, { attribute: "class", defaultTheme: defaultTheme, enableSystem: true, forcedTheme: forcedTheme, storageKey: storageKey, children: children }));
};
