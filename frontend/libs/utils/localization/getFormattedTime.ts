import { toDate } from "./helpers/toDate";
import type { GetFormattedTime } from "./types/getFormattedTime";

export const getFormattedTime: GetFormattedTime = (value, options = {}): string => {
  const date = toDate(value);
  if (!Number.isFinite(date.getTime())) throw new RangeError("Date value is invalid");
  const { locale = "en", ...formatOptions } = options;
  return new Intl.DateTimeFormat(locale, { hour: "numeric", minute: "2-digit", ...formatOptions }).format(date);
};
