import { createContext, useMemo } from "react";
import type React from "react";
import { setActiveTranslator } from "./hooks/useInternationalization/helpers/useInternationalization.activeTranslator";
import { createTranslator } from "./hooks/useInternationalization/helpers/useInternationalization.translator";
import { getLocalizationCatalog } from "./helpers/localizationProvider/localizationProvider.getCatalog";
import { DEFAULT_LOCALE, EMPTY_TRANSLATION_CATALOGS } from "./hooks/useInternationalization/constants/locale";
import type { LocalizationContextValue } from "./types/localizationProvider.contextValue";
import type { LocalizationProviderProps } from "./types/localizationProvider.props";

export const LocalizationContext = createContext<LocalizationContextValue | null>(null);

export const LocalizationProvider = (props: LocalizationProviderProps): React.JSX.Element => {
  const { catalogs = EMPTY_TRANSLATION_CATALOGS, children, fallbackLocale = DEFAULT_LOCALE, locale = DEFAULT_LOCALE, timeZone } = props;
  const value = useMemo<LocalizationContextValue>(() => {
    const catalog = getLocalizationCatalog(catalogs, locale, fallbackLocale);
    return { locale, ...(timeZone ? { timeZone } : {}), translate: createTranslator(catalog) };
  }, [catalogs, fallbackLocale, locale, timeZone]);
  setActiveTranslator(value.translate);
  return <LocalizationContext.Provider value={value}>{children}</LocalizationContext.Provider>;
};
