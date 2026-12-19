import { jsx as _jsx } from "react/jsx-runtime";
import { createContext, useMemo } from "react";
import { setActiveTranslator } from "./hooks/useInternationalization/helpers/useInternationalization.activeTranslator";
import { createTranslator } from "./hooks/useInternationalization/helpers/useInternationalization.translator";
import { getLocalizationCatalog } from "./helpers/localizationProvider/localizationProvider.getCatalog";
import { DEFAULT_LOCALE, EMPTY_TRANSLATION_CATALOGS } from "./hooks/useInternationalization/constants/locale";
export const LocalizationContext = createContext(null);
export const LocalizationProvider = (props) => {
    const { catalogs = EMPTY_TRANSLATION_CATALOGS, children, fallbackLocale = DEFAULT_LOCALE, locale = DEFAULT_LOCALE, timeZone } = props;
    const value = useMemo(() => {
        const catalog = getLocalizationCatalog(catalogs, locale, fallbackLocale);
        return { locale, ...(timeZone ? { timeZone } : {}), translate: createTranslator(catalog) };
    }, [catalogs, fallbackLocale, locale, timeZone]);
    setActiveTranslator(value.translate);
    return _jsx(LocalizationContext.Provider, { value: value, children: children });
};
