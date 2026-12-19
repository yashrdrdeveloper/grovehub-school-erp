import { toDate } from "./helpers/toDate";
import type { GetFormattedDate } from "./types/getFormattedDate";

export const getFormattedDate: GetFormattedDate = (value, options = {}): string => {
  const date = toDate(value);
  if (!Number.isFinite(date.getTime())) throw new RangeError("Date value is invalid");
  const { locale = "en", ...formatOptions } = options;
  const dateOptions = typeof value === "string" && /^\d{4}-\d{2}-\d{2}$/u.test(value) ? { timeZone: "UTC", ...formatOptions } : formatOptions;
  return new Intl.DateTimeFormat(locale, { dateStyle: "medium", ...dateOptions }).format(date);
};
