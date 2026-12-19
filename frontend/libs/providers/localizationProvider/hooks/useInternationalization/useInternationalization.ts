import { useContext, useMemo } from "react";
import { LocalizationContext } from "../../LocalizationProvider";
import { getInternationalizationFormatOptions } from "./helpers/useInternationalization.getLocalizedFormatOptions";
import { getFormattedCurrency as formatCurrency } from "../../../../utils/localization/getFormattedCurrency";
import { getFormattedDate as formatDate } from "../../../../utils/localization/getFormattedDate";
import { getFormattedDateAndTime as formatDateAndTime } from "../../../../utils/localization/getFormattedDateAndTime";
import { getFormattedNumber as formatNumber } from "../../../../utils/localization/getFormattedNumber";
import { getFormattedRelativeTime as formatRelativeTime } from "../../../../utils/localization/getFormattedRelativeTime";
import { getFormattedTime as formatTime } from "../../../../utils/localization/getFormattedTime";
import type { UseInternationalization } from "./types/useInternationalization";

export const useInternationalization: UseInternationalization = () => {
  const context = useContext(LocalizationContext);
  if (context === null) throw new Error("useInternationalization must be used within LibraryProvider.");

  return useMemo(
    () => ({
      locale: context.locale,
      __: context.translate,
      getFormattedNumber: (value, options = {}) =>
        formatNumber(
          value,
          getInternationalizationFormatOptions(options, context.locale)
        ),
      getFormattedCurrency: (value, options) =>
        formatCurrency(
          value,
          getInternationalizationFormatOptions(options, context.locale)
        ),
      getFormattedDate: (value, options = {}) =>
        formatDate(
          value,
          getInternationalizationFormatOptions(
            options,
            context.locale,
            context.timeZone
          )
        ),
      getFormattedTime: (value, options = {}) =>
        formatTime(
          value,
          getInternationalizationFormatOptions(
            options,
            context.locale,
            context.timeZone
          )
        ),
      getFormattedDateAndTime: (value, options = {}) =>
        formatDateAndTime(
          value,
          getInternationalizationFormatOptions(
            options,
            context.locale,
            context.timeZone
          )
        ),
      getFormattedRelativeTime: (value, options = {}) =>
        formatRelativeTime(
          value,
          getInternationalizationFormatOptions(options ?? {}, context.locale)
        ),
    }),
    [context]
  );
};
