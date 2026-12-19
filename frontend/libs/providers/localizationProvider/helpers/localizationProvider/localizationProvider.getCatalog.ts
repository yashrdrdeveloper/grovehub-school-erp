import { EMPTY_TRANSLATION_CATALOG } from "../../hooks/useInternationalization/constants/locale";
import type { TranslationCatalog, TranslationCatalogs } from "../../hooks/useInternationalization/types/translate";

export const getLocalizationCatalog = (
  catalogs: TranslationCatalogs,
  locale: string,
  fallbackLocale: string,
): TranslationCatalog => catalogs[locale] ?? catalogs[fallbackLocale] ?? EMPTY_TRANSLATION_CATALOG;
