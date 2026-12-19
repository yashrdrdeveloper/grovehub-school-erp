import type { Preview } from "@storybook/react-vite";
import { LocalizationProvider } from "../i18n/providers/localizationProvider/LocalizationProvider";
import { ThemeProvider } from "../ui/components/themeProvider/ThemeProvider";
import "../ui/styles/entry";

const preview: Preview = {
  globalTypes: {
    theme: {
      description: "Color theme",
      toolbar: { title: "Theme", icon: "circlehollow", items: ["system", "light", "dark"], dynamicTitle: true },
    },
    locale: {
      description: "Story locale",
      toolbar: { title: "Locale", icon: "globe", items: ["en", "hi"], dynamicTitle: true },
    },
  },
  initialGlobals: { theme: "system", locale: "en" },
  parameters: {
    layout: "padded",
    controls: { expanded: true },
    viewport: {
      options: {
        mobile: { name: "Mobile · 390", styles: { width: "390px", height: "844px" }, type: "mobile" },
        tablet: { name: "Tablet · 768", styles: { width: "768px", height: "1024px" }, type: "tablet" },
        desktop: { name: "Desktop · 1280", styles: { width: "1280px", height: "800px" }, type: "desktop" },
        largeDesktop: { name: "Large desktop · 1920", styles: { width: "1920px", height: "1080px" }, type: "desktop" },
      },
      defaultViewport: "responsive",
    },
    a11y: { test: "error" },
  },
  decorators: [
    (Story, context) => {
      const theme = context.globals.theme;
      return <ThemeProvider defaultTheme={theme === "system" ? "system" : theme} forcedTheme={theme === "system" ? undefined : theme}><LocalizationProvider locale={context.globals.locale ?? "en"}><Story /></LocalizationProvider></ThemeProvider>;
    },
  ],
};

export default preview;
