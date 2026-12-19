import type { ParseFiniteNumber } from "./types/parseFiniteNumber";

export const parseFiniteNumber: ParseFiniteNumber = (value): number | undefined => {
  if (typeof value === "string" && value.trim() === "") return undefined;
  const parsed = typeof value === "number" ? value : Number(value);
  return Number.isFinite(parsed) ? parsed : undefined;
};
