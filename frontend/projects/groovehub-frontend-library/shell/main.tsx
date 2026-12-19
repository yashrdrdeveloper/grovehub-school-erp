import { createRoot } from "react-dom/client";
import "@groovehub/frontend-libs/styles.css";
import { LibraryProvider } from "@groovehub/frontend-libs/providers";
import { LibraryApp } from "../apps/catalog/LibraryApp";

const rootElement = document.getElementById("root");
const previewTheme = new URLSearchParams(window.location.search).get("theme");
const themeProps: { forcedTheme?: "dark" | "light" } = {};

if (previewTheme === "dark" || previewTheme === "light") {
  themeProps.forcedTheme = previewTheme;
}

if (rootElement !== null) {
  createRoot(rootElement).render(
    <LibraryProvider theme={themeProps}>
      <LibraryApp />
    </LibraryProvider>,
  );
}
