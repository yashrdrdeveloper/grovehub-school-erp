import { jsx as _jsx } from "react/jsx-runtime";
import { createContext, useMemo } from "react";
import { createTranslator } from "../../helpers/createTranslator";
import { DEFAULT_LOCALE, EMPTY_TRANSLATION_CATALOG, EMPTY_TRANSLATION_CATALOGS } from "../../constants/locale";
export const LocalizationContext = createContext(null);
export const LocalizationProvider = (props) => {
    const { catalogs = EMPTY_TRANSLATION_CATALOGS, children, fallbackLocale = DEFAULT_LOCALE, locale = DEFAULT_LOCALE, timeZone } = props;
    const value = useMemo(() => {
        const catalog = catalogs[locale] ?? catalogs[fallbackLocale] ?? EMPTY_TRANSLATION_CATALOG;
        return { locale, ...(timeZone ? { timeZone } : {}), translate: createTranslator(catalog) };
    }, [catalogs, fallbackLocale, locale, timeZone]);
    return _jsx(LocalizationContext.Provider, { value: value, children: children });
};
