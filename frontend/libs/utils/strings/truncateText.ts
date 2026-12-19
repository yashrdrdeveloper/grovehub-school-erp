import type { TruncateText } from "./types/truncateText";

export const truncateText: TruncateText = (value, maximumLength): string => {
  if (!Number.isInteger(maximumLength) || maximumLength < 0) throw new RangeError("maximumLength must be a non-negative integer");
  if (value.length <= maximumLength) return value;
  if (maximumLength <= 1) return value.slice(0, maximumLength);
  return `${value.slice(0, maximumLength - 1)}…`;
};
