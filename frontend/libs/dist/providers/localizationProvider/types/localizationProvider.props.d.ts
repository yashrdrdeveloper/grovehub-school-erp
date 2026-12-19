import type React from "react";
import type { TranslationCatalogs } from "../hooks/useInternationalization/types/translate";
export interface LocalizationProviderProps {
    children: React.ReactNode;
    locale?: string;
    fallbackLocale?: string;
    timeZone?: string;
    catalogs?: TranslationCatalogs;
}
