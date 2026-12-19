import find from "lodash/find";
import type { GetFormattedRelativeTime } from "./types/getFormattedRelativeTime";

const RELATIVE_UNITS = [
  { seconds: 31_536_000, unit: "year" },
  { seconds: 2_592_000, unit: "month" },
  { seconds: 86_400, unit: "day" },
  { seconds: 3_600, unit: "hour" },
  { seconds: 60, unit: "minute" },
  { seconds: 1, unit: "second" },
] as const;

export const getFormattedRelativeTime: GetFormattedRelativeTime = (value, options = {}): string => {
  const { locale = "en", now = new Date(), style = "long" } = options;
  const timestamp = value instanceof Date ? value.getTime() : value;
  if (!Number.isFinite(timestamp) || !Number.isFinite(now.getTime())) throw new RangeError("Relative time value is invalid");
  const difference = (timestamp - now.getTime()) / 1000;
  const selected = find(RELATIVE_UNITS, (candidate) => Math.abs(difference) >= candidate.seconds) ?? { seconds: 1, unit: "second" };
  return new Intl.RelativeTimeFormat(locale, { numeric: "auto", style }).format(Math.round(difference / selected.seconds), selected.unit);
};
