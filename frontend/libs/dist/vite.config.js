import tailwindcss from "@tailwindcss/vite";
import { defineConfig } from "vite";
export default defineConfig({
    plugins: [tailwindcss()],
    build: {
        lib: {
            entry: "ui/styles/entry.ts",
            formats: ["es"],
            fileName: "styles-entry",
            cssFileName: "styles"
        },
        emptyOutDir: true
    }
});
