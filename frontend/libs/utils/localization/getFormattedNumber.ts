import type { GetFormattedNumber } from "./types/getFormattedNumber";

export const getFormattedNumber: GetFormattedNumber = (value, options = {}): string => {
  if (!Number.isFinite(value)) throw new RangeError("Number must be finite");
  const { locale = "en", ...formatOptions } = options;
  return new Intl.NumberFormat(locale, formatOptions).format(value);
};
