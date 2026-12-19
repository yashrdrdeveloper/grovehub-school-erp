import type { GetInternationalizationFormatOptions } from "./types/useInternationalization.getLocalizedFormatOptions";

export const getInternationalizationFormatOptions: GetInternationalizationFormatOptions = (options, locale, fallbackTimeZone) => {
  const timeZone = options.timeZone ?? fallbackTimeZone;

  return {
    ...options,
    locale,
    ...(timeZone === undefined ? {} : { timeZone }),
  };
};
