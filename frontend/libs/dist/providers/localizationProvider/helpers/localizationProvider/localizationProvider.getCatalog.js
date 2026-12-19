import { EMPTY_TRANSLATION_CATALOG } from "../../hooks/useInternationalization/constants/locale";
export const getLocalizationCatalog = (catalogs, locale, fallbackLocale) => catalogs[locale] ?? catalogs[fallbackLocale] ?? EMPTY_TRANSLATION_CATALOG;
