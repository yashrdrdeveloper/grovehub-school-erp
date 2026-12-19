import type React from "react";
import type { TranslationCatalogs, Translate } from "../../types/translate";
export interface LocalizationContextValue {
    locale: string;
    timeZone?: string;
    translate: Translate;
}
export declare const LocalizationContext: React.Context<LocalizationContextValue | null>;
export interface LocalizationProviderProps {
    children: React.ReactNode;
    locale?: string;
    fallbackLocale?: string;
    timeZone?: string;
    catalogs?: TranslationCatalogs;
}
export declare const LocalizationProvider: (props: LocalizationProviderProps) => React.JSX.Element;
