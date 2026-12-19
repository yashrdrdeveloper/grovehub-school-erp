import type { LucideIcon } from "lucide-react";
import type { ThemeOption } from "./theme.themeOption";
export interface ThemeOptionsConfig {
    icon: LucideIcon;
    label: string;
    nextOption: ThemeOption;
}
