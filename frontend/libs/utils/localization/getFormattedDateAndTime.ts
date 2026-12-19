import { toDate } from "./helpers/toDate";
import type { GetFormattedDateAndTime } from "./types/getFormattedDateAndTime";

export const getFormattedDateAndTime: GetFormattedDateAndTime = (value, options = {}): string => {
  const date = toDate(value);
  if (!Number.isFinite(date.getTime())) throw new RangeError("Date value is invalid");
  const { locale = "en", ...formatOptions } = options;
  return new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeStyle: "short", ...formatOptions }).format(date);
};
