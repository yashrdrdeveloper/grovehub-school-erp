import { useContext, useMemo } from "react";
import { LocalizationContext } from "../../i18n/providers/localizationProvider/LocalizationProvider";
import { createTranslator } from "../../i18n/helpers/createTranslator";
import { EMPTY_TRANSLATION_CATALOG, DEFAULT_LOCALE } from "../../i18n/constants/locale";
import { getFormattedCurrency as formatCurrency } from "../../utils/localization/getFormattedCurrency";
import { getFormattedDate as formatDate } from "../../utils/localization/getFormattedDate";
import { getFormattedDateAndTime as formatDateAndTime } from "../../utils/localization/getFormattedDateAndTime";
import { getFormattedNumber as formatNumber } from "../../utils/localization/getFormattedNumber";
import { getFormattedRelativeTime as formatRelativeTime } from "../../utils/localization/getFormattedRelativeTime";
import { getFormattedTime as formatTime } from "../../utils/localization/getFormattedTime";
import type { UseLocalization } from "../types/useLocalization";
import type { LocalizationContextValue } from "../../i18n/providers/localizationProvider/LocalizationProvider";

const DEFAULT_CONTEXT: LocalizationContextValue = { locale: DEFAULT_LOCALE, translate: createTranslator(EMPTY_TRANSLATION_CATALOG) };

export const useLocalization: UseLocalization = () => {
  const context = useContext(LocalizationContext) ?? DEFAULT_CONTEXT;
  return useMemo(() => ({
    locale: context.locale,
    __: context.translate,
    getFormattedNumber: (value, options = {}) => formatNumber(value, { ...options, locale: context.locale }),
    getFormattedCurrency: (value, options) => formatCurrency(value, { ...options, locale: context.locale }),
    getFormattedDate: (value, options = {}) => formatDate(value, { ...options, locale: context.locale, ...((options.timeZone ?? context.timeZone) ? { timeZone: options.timeZone ?? context.timeZone } : {}) }),
    getFormattedTime: (value, options = {}) => formatTime(value, { ...options, locale: context.locale, ...((options.timeZone ?? context.timeZone) ? { timeZone: options.timeZone ?? context.timeZone } : {}) }),
    getFormattedDateAndTime: (value, options = {}) => formatDateAndTime(value, { ...options, locale: context.locale, ...((options.timeZone ?? context.timeZone) ? { timeZone: options.timeZone ?? context.timeZone } : {}) }),
    getFormattedRelativeTime: (value, options = {}) => formatRelativeTime(value, { ...options, locale: context.locale }),
  }), [context]);
};
