import { createContext, useMemo } from "react";
import type React from "react";
import { createTranslator } from "../../helpers/createTranslator";
import { DEFAULT_LOCALE, EMPTY_TRANSLATION_CATALOG, EMPTY_TRANSLATION_CATALOGS } from "../../constants/locale";
import type { TranslationCatalogs, Translate } from "../../types/translate";

export interface LocalizationContextValue {
  locale: string;
  timeZone?: string;
  translate: Translate;
}

export const LocalizationContext = createContext<LocalizationContextValue | null>(null);

export interface LocalizationProviderProps {
  children: React.ReactNode;
  locale?: string;
  fallbackLocale?: string;
  timeZone?: string;
  catalogs?: TranslationCatalogs;
}

export const LocalizationProvider = (props: LocalizationProviderProps): React.JSX.Element => {
  const { catalogs = EMPTY_TRANSLATION_CATALOGS, children, fallbackLocale = DEFAULT_LOCALE, locale = DEFAULT_LOCALE, timeZone } = props;
  const value = useMemo<LocalizationContextValue>(() => {
    const catalog = catalogs[locale] ?? catalogs[fallbackLocale] ?? EMPTY_TRANSLATION_CATALOG;
    return { locale, ...(timeZone ? { timeZone } : {}), translate: createTranslator(catalog) };
  }, [catalogs, fallbackLocale, locale, timeZone]);
  return <LocalizationContext.Provider value={value}>{children}</LocalizationContext.Provider>;
};
